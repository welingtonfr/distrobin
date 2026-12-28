package catalog

import (
	"context"
	"errors"
	"log"
	"net/http"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/response"
	"github.com/welingtonfr/distrobin/internal/version"
)

type Controller struct {
	service *Service
	secret  []byte
}

func (c *Controller) Packages(w http.ResponseWriter, r *http.Request) {
	packages, err := c.service.Packages(r.Context())
	if err != nil {
		fail(w, err)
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
	target, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, ErrNotFound)
		return
	}
	found, err := find(r.Context(), target)
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, found)
}

func redirect(w http.ResponseWriter, r *http.Request, find func(context.Context, uuid.UUID) (string, error)) {
	target, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, ErrNotFound)
		return
	}
	link, err := find(r.Context(), target)
	if err != nil {
		fail(w, err)
		return
	}
	http.Redirect(w, r, link, http.StatusFound)
}

func fail(w http.ResponseWriter, err error) {
	for _, target := range []error{ErrNotFound, version.ErrNotFound} {
		if errors.Is(err, target) {
			failure.Write(w, http.StatusNotFound, target)
			return
		}
	}
	log.Printf("catálogo: %v", err)
	failure.Write(w, http.StatusInternalServerError, failure.Internal)
}
