package publishkey

import (
	"context"
	"net/http"
	"strings"

	"github.com/welingtonfr/distrobin/internal/auth"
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

type contextKey struct{}

func Current(ctx context.Context) (Key, bool) {
	t, ok := ctx.Value(contextKey{}).(Key)
	return t, ok
}

func (c *Controller) Require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			failure.Write(w, r, ErrUnauthorized)
			return
		}
		t, err := c.service.Authenticate(r.Context(), secret)
		if err != nil {
			failure.Write(w, r, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, t)))
	}
}

func (c *Controller) List(w http.ResponseWriter, r *http.Request) {
	packageID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	keys, err := c.service.List(r.Context(), packageID)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, keys)
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	packageID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	user, ok := auth.CurrentUser(r.Context())
	if !ok {
		failure.Write(w, r, failure.Unauthenticated)
		return
	}
	body, ok := request.Decode[struct {
		Name         string `json:"name"`
		AutoApprove  bool   `json:"autoApprove"`
		Days         int    `json:"days"`
		NeverExpires bool   `json:"neverExpires"`
	}](w, r)
	if !ok {
		return
	}
	t, secret, err := c.service.Create(r.Context(),
		Key{Name: body.Name, AutoApprove: body.AutoApprove, PackageID: packageID, CreatedBy: user.ID}, body.Days, body.NeverExpires)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusCreated, map[string]any{"key": t, "secret": secret})
}

func (c *Controller) Revoke(w http.ResponseWriter, r *http.Request) {
	keyID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	if err := c.service.Revoke(r.Context(), keyID); err != nil {
		failure.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
