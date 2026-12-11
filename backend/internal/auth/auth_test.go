package auth

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"
)

type memoryStore map[string]User

func (m memoryStore) Create(_ context.Context, u User) error {
	if _, ok := m[u.Email]; ok {
		return ErrEmailTaken
	}
	m[u.Email] = u
	return nil
}

func (m memoryStore) FindByEmail(_ context.Context, email string) (User, error) {
	u, ok := m[email]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return u, nil
}

func (m memoryStore) FindByID(_ context.Context, userID uuid.UUID) (User, error) {
	for _, u := range m {
		if u.ID == userID {
			return u, nil
		}
	}
	return User{}, ErrUserNotFound
}

func (m memoryStore) List(_ context.Context, limit, offset int) ([]User, int, error) {
	users := slices.SortedFunc(maps.Values(m), func(a, b User) int { return strings.Compare(a.Email, b.Email) })
	start := min(offset, len(users))
	return users[start:min(start+limit, len(users))], len(users), nil
}

func (m memoryStore) UpdateRole(_ context.Context, userID uuid.UUID, role Role) error {
	for email, u := range m {
		if u.ID == userID {
			u.Role = role
			m[email] = u
			return nil
		}
	}
	return ErrUserNotFound
}

func (m memoryStore) UpdatePassword(_ context.Context, userID uuid.UUID, hash string) error {
	for email, u := range m {
		if u.ID == userID {
			u.PasswordHash = hash
			m[email] = u
			return nil
		}
	}
	return ErrUserNotFound
}

func (m memoryStore) Delete(_ context.Context, userID uuid.UUID) error {
	for email, u := range m {
		if u.ID == userID {
			delete(m, email)
			return nil
		}
	}
	return ErrUserNotFound
}

func TestBootstrap(t *testing.T) {
	ctx := context.Background()
	store := memoryStore{}
	service, err := NewService(store, nil)
	if err != nil {
		t.Fatal(err)
	}
	created, err := service.Bootstrap(ctx, "Admin", "admin@example.com", "password123")
	if err != nil || !created || store["admin@example.com"].Role != Superadmin {
		t.Fatalf("first run: %v %v", created, err)
	}
	created, err = service.Bootstrap(ctx, "Other", "other@example.com", "password123")
	if err != nil || created || len(store) != 1 {
		t.Errorf("created a second superadmin: %v %v", created, err)
	}
}

func TestRegisterAndLogin(t *testing.T) {
	issuer, err := NewIssuer(strings.Repeat("x", 32), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewService(memoryStore{}, issuer)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	controller := NewController(service)
	mux.HandleFunc("POST /auth/register", controller.Register)
	mux.HandleFunc("POST /auth/login", controller.Login)
	mux.HandleFunc("GET /auth/me", NewMiddleware(service).Require(controller.Me))
	var session *http.Cookie

	for _, c := range []struct {
		path, body string
		status     int
	}{
		{"/auth/register", `{"name":"Ana","email":"Ana@x.com","password":"12345678"}`, 201},
		{"/auth/register", `{"name":"Ana","email":"ana@x.com","password":"12345678"}`, 409},
		{"/auth/register", `{"name":"Ana","email":"b@x.com","password":"123"}`, 400},
		{"/auth/login", `{"email":"ana@x.com","password":"12345678"}`, 204},
		{"/auth/login", `{"email":"ana@x.com","password":"errada123"}`, 401},
		{"/auth/login", `{"email":"nao@x.com","password":"12345678"}`, 401},
		{"/auth/login", `{`, 400},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", c.path, strings.NewReader(c.body)))
		if w.Code != c.status {
			t.Errorf("%s %s: status %d, esperado %d", c.path, c.body, w.Code, c.status)
		}
		if w.Code == 204 {
			cookies := w.Result().Cookies()
			if len(cookies) != 1 || cookies[0].Value == "" || !cookies[0].HttpOnly || !cookies[0].Secure ||
				cookies[0].SameSite != http.SameSiteStrictMode || w.Body.Len() != 0 {
				t.Errorf("cookie de sessão incorreto: %v", cookies)
			}
			session = cookies[0]
		}
	}

	me := func(cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/auth/me", nil)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if w := me(session); w.Code != 200 || !strings.Contains(w.Body.String(), "ana@x.com") || strings.Contains(w.Body.String(), "argon2") {
		t.Errorf("me: %d %s", w.Code, w.Body)
	}
	for _, cookie := range []*http.Cookie{nil, {Name: "session", Value: session.Value + "x"}} {
		if w := me(cookie); w.Code != 401 {
			t.Errorf("me sem sessão válida: status %d", w.Code)
		}
	}
}
