package update

import (
	"errors"
	"log"
	"net/http"
	"uuid"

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
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusOK, result)
}

func (c *Controller) SavePolicy(w http.ResponseWriter, r *http.Request) {
	packageID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, ErrUnavailable)
		return
	}
	policy, ok := request.Decode[release.Policy](w, r)
	if !ok {
		return
	}
	if err := c.service.SavePolicy(r.Context(), packageID, policy); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, err error) {
	for target, status := range map[error]int{
		ErrUnavailable:  http.StatusNotFound,
		ErrInvalidQuery: http.StatusBadRequest,
		ErrInvalidKey:   http.StatusBadRequest,

		ErrInvalidIdentifier: http.StatusBadRequest,
		ErrIdentifierTaken:   http.StatusConflict,
	} {
		if errors.Is(err, target) {
			failure.Write(w, status, target)
			return
		}
	}
	log.Printf("atualização: %v", err)
	failure.Write(w, http.StatusInternalServerError, failure.Internal)
}
