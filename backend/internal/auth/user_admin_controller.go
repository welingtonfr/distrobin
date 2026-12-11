package auth

import (
	"net/http"
	"strconv"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/request"
	"github.com/welingtonfr/distrobin/internal/core/response"
)

type userView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  Role   `json:"role"`
}

func (c *Controller) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 1
	}
	found, err := c.service.ListUsers(r.Context(), page)
	if err != nil {
		fail(w, err)
		return
	}
	items := make([]userView, 0, len(found.Items))
	for _, u := range found.Items {
		items = append(items, userView{ID: u.ID.String(), Name: u.Name, Email: u.Email, Role: u.Role})
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusOK, map[string]any{
		"items": items, "total": found.Total, "page": found.Page, "pageSize": found.PageSize,
	})
}

func (c *Controller) SetRole(w http.ResponseWriter, r *http.Request) {
	actor, ok := CurrentUser(r.Context())
	if !ok {
		fail(w, ErrUnauthenticated)
		return
	}
	userID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, ErrUserNotFound)
		return
	}
	body, ok := request.Decode[struct {
		Role Role `json:"role"`
	}](w, r)
	if !ok {
		return
	}
	if err := c.service.SetRole(r.Context(), actor, userID, body.Role); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *Controller) DeleteUser(w http.ResponseWriter, r *http.Request) {
	actor, ok := CurrentUser(r.Context())
	if !ok {
		fail(w, ErrUnauthenticated)
		return
	}
	userID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, ErrUserNotFound)
		return
	}
	if err := c.service.DeleteUser(r.Context(), actor, userID); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *Controller) ChangePassword(w http.ResponseWriter, r *http.Request) {
	actor, ok := CurrentUser(r.Context())
	if !ok {
		fail(w, ErrUnauthenticated)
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
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
