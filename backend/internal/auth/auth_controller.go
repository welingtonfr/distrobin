package auth

import (
	"net/http"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/request"
	"github.com/welingtonfr/distrobin/internal/core/response"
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
		failure.Write(w, r, err)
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
		failure.Write(w, r, err)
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
		failure.Write(w, r, failure.Unauthenticated)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusOK, user)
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
