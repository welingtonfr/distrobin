package update

import (
	"net/http"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/core/request"
	"github.com/welingtonfr/distrobin/internal/core/response"
	"github.com/welingtonfr/distrobin/internal/platform"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) Check(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	result, err := c.service.Check(r.Context(), Query{
		Identifier: r.PathValue("identifier"),
		Platform:   platform.Platform(params.Get("platform")),
		Arch:       platform.Arch(params.Get("arch")),
		Current:    params.Get("current"),
		Format:     params.Get("format"),
	})
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusOK, result)
}

func (c *Controller) SavePolicy(w http.ResponseWriter, r *http.Request) {
	packageID, ok := request.ID(w, r, ErrUnavailable)
	if !ok {
		return
	}
	policy, ok := request.Decode[release.Policy](w, r)
	if !ok {
		return
	}
	if err := c.service.SavePolicy(r.Context(), packageID, policy); err != nil {
		failure.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
