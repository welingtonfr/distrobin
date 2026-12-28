package auth

import (
	"net/http"
	"strconv"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/request"
	"github.com/welingtonfr/distrobin/internal/core/response"
)

func (c *Controller) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 1
	}
	found, err := c.service.ListUsers(r.Context(), page)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusOK, found)
}

func (c *Controller) SetRole(w http.ResponseWriter, r *http.Request) {
	actor, ok := CurrentUser(r.Context())
	if !ok {
		failure.Write(w, r, failure.Unauthenticated)
		return
	}
	userID, ok := request.ID(w, r, ErrUserNotFound)
	if !ok {
		return
	}
	body, ok := request.Decode[struct {
		Role Role `json:"role"`
	}](w, r)
	if !ok {
		return
	}
	if err := c.service.SetRole(r.Context(), actor, userID, body.Role); err != nil {
		failure.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *Controller) DeleteUser(w http.ResponseWriter, r *http.Request) {
	actor, ok := CurrentUser(r.Context())
	if !ok {
		failure.Write(w, r, failure.Unauthenticated)
		return
	}
	userID, ok := request.ID(w, r, ErrUserNotFound)
	if !ok {
		return
	}
	if err := c.service.DeleteUser(r.Context(), actor, userID); err != nil {
		failure.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *Controller) ChangePassword(w http.ResponseWriter, r *http.Request) {
	actor, ok := CurrentUser(r.Context())
	if !ok {
		failure.Write(w, r, failure.Unauthenticated)
		return
	}
	body, ok := request.Decode[struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}](w, r)
	if !ok {
		return
	}
	if err := c.service.ChangePassword(r.Context(), actor, body.Current, body.New); err != nil {
		failure.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
