package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/request"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

type credentials struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (c *Controller) Register(w http.ResponseWriter, r *http.Request) {
	body, ok := request.Decode[credentials](w, r)
	if !ok {
		return
	}
	if err := c.service.Register(r.Context(), body.Name, body.Email, body.Password); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (c *Controller) Login(w http.ResponseWriter, r *http.Request) {
	body, ok := request.Decode[credentials](w, r)
	if !ok {
		return
	}
	token, err := c.service.Login(r.Context(), body.Email, body.Password)
	if err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, sessionCookie(token, int(c.service.issuer.ttl.Seconds())))
	w.WriteHeader(http.StatusNoContent)
}

func (c *Controller) Logout(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, sessionCookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

func (c *Controller) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := CurrentUser(r.Context())
	if !ok {
		fail(w, ErrUnauthenticated)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	err := json.NewEncoder(w).Encode(map[string]any{
		"id": user.ID.String(), "name": user.Name, "email": user.Email, "role": user.Role,
	})

	if err != nil {
		log.Printf("responder me: %v", err)
	}
}

func sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     "session",
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
}

func fail(w http.ResponseWriter, err error) {
	for target, status := range map[error]int{
		ErrInvalidInput:       http.StatusBadRequest,
		ErrInvalidCredentials: http.StatusUnauthorized,
		ErrUnauthenticated:    http.StatusUnauthorized,
		ErrEmailTaken:         http.StatusConflict,
		ErrInvalidRole:        http.StatusBadRequest,
		ErrOwnRole:            http.StatusForbidden,
		ErrRoleDenied:         http.StatusForbidden,
		ErrUserNotFound:       http.StatusNotFound,
		ErrOwnDelete:          http.StatusForbidden,
		ErrInvalidPassword:    http.StatusBadRequest,
		ErrWrongPassword:      http.StatusBadRequest,
	} {
		if errors.Is(err, target) {
			failure.Write(w, status, target)
			return
		}
	}
	log.Printf("auth: %v", err)
	failure.Write(w, http.StatusInternalServerError, failure.Internal)
}
