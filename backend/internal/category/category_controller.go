package category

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

type input struct {
	Name  string `json:"name"`
	Order int    `json:"order"`
}

func (c *Controller) List(w http.ResponseWriter, r *http.Request) {
	categories, err := c.service.List(r.Context())
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, categories)
}

func (c *Controller) Find(w http.ResponseWriter, r *http.Request) {
	categoryID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	found, err := c.service.Find(r.Context(), categoryID)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, found)
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	body, ok := request.Decode[input](w, r)
	if !ok {
		return
	}
	created, err := c.service.Create(r.Context(), body.Name, body.Order)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request) {
	categoryID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	body, ok := request.Decode[input](w, r)
	if !ok {
		return
	}
	updated, err := c.service.Update(r.Context(), categoryID, body.Name, body.Order)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (c *Controller) Delete(w http.ResponseWriter, r *http.Request) {
	categoryID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	if err := c.service.Delete(r.Context(), categoryID); err != nil {
		failure.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
