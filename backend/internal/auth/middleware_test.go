package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/welingtonfr/distrobin/internal/core/id"
)

func TestRequire(t *testing.T) {
	issuer, err := NewIssuer(strings.Repeat("x", 32), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	store := memoryStore{}
	middleware := NewMiddleware(&Service{users: store, issuer: issuer})
	ok := func(http.ResponseWriter, *http.Request) {}
	write := middleware.Require(ok, Admin, Superadmin)
	read := middleware.Require(ok)

	for role, want := range map[Role]int{Guest: 403, Tester: 403, Admin: 200, Superadmin: 200} {
		user := User{ID: id.New(), Email: string(role), Role: role}
		store[user.Email] = user
		token, err := issuer.Issue(user.ID, role)
		if err != nil {
			t.Fatal(err)
		}
		for handler, status := range map[*http.HandlerFunc]int{&write: want, &read: 200} {
			r := httptest.NewRequest("POST", "/", nil)
			r.AddCookie(sessionCookie(token, 60))
			w := httptest.NewRecorder()
			(*handler)(w, r)
			if w.Code != status {
				t.Errorf("%s: status %d, esperado %d", role, w.Code, status)
			}
		}
	}
	w := httptest.NewRecorder()
	read(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 401 {
		t.Errorf("sem login: status %d", w.Code)
	}
}
