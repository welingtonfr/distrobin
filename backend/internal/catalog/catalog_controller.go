package catalog

import (
	"context"
	"net/http"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/request"
	"github.com/welingtonfr/distrobin/internal/core/response"
	"github.com/welingtonfr/distrobin/internal/pkg"
)

type Controller struct {
	service *Service
	secret  []byte
}

func (c *Controller) Packages(w http.ResponseWriter, r *http.Request) {
	packages, err := c.service.Packages(r.Context())
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, packages)
}

func (c *Controller) Package(w http.ResponseWriter, r *http.Request) {
	answer(w, r, c.service.Package)
}

func (c *Controller) Builds(w http.ResponseWriter, r *http.Request) {
	answer(w, r, c.service.Builds)
}

func (c *Controller) Logo(w http.ResponseWriter, r *http.Request) {
	redirect(w, r, c.service.LogoURL)
}

func (c *Controller) Download(w http.ResponseWriter, r *http.Request) {
	redirect(w, r, c.service.DownloadURL)
}

func answer[T any](w http.ResponseWriter, r *http.Request, find func(context.Context, uuid.UUID) (T, error)) {
	target, ok := request.ID(w, r, pkg.ErrNotFound)
	if !ok {
		return
	}
	found, err := find(r.Context(), target)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, found)
}

func redirect(w http.ResponseWriter, r *http.Request, find func(context.Context, uuid.UUID) (string, error)) {
	target, ok := request.ID(w, r, pkg.ErrNotFound)
	if !ok {
		return
	}
	link, err := find(r.Context(), target)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.Redirect(w, r, link)
}
