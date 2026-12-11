package publishkey

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"uuid"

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
			fail(w, ErrUnauthorized)
			return
		}
		t, err := c.service.Authenticate(r.Context(), secret)
		if err != nil {
			fail(w, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, t)))
	}
}

func (c *Controller) List(w http.ResponseWriter, r *http.Request) {
	packageID, ok := pathID(w, r)
	if !ok {
		return
	}
	keys, err := c.service.List(r.Context(), packageID)
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, keys)
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	packageID, ok := pathID(w, r)
	if !ok {
		return
	}
	user, ok := auth.CurrentUser(r.Context())
	if !ok {
		failure.Write(w, http.StatusUnauthorized, failure.Unauthenticated)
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
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusCreated, map[string]any{"key": t, "secret": secret})
}

func (c *Controller) Revoke(w http.ResponseWriter, r *http.Request) {
	keyID, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := c.service.Revoke(r.Context(), keyID); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	parsed, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, ErrNotFound)
		return parsed, false
	}
	return parsed, true
}

func fail(w http.ResponseWriter, err error) {
	for target, status := range map[error]int{
		ErrInvalidInput:   http.StatusBadRequest,
		ErrInvalidPackage: http.StatusBadRequest,
		ErrUnauthorized:   http.StatusUnauthorized,
		ErrNotFound:       http.StatusNotFound,
	} {
		if errors.Is(err, target) {
			failure.Write(w, status, target)
			return
		}
	}
	log.Printf("chave de publicação: %v", err)
	failure.Write(w, http.StatusInternalServerError, failure.Internal)
}
