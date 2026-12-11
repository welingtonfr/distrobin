package pkg

import (
	"errors"
	"log"
	"net/http"
	"uuid"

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
	Name        string     `json:"name"`
	Description string     `json:"description"`
	CategoryID  *uuid.UUID `json:"categoryId"`
}

func (c *Controller) List(w http.ResponseWriter, r *http.Request) {
	packages, err := c.service.List(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, packages)
}

func (c *Controller) Find(w http.ResponseWriter, r *http.Request) {
	packageID, ok := pathID(w, r)
	if !ok {
		return
	}
	found, err := c.service.Find(r.Context(), packageID)
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, found)
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	body, ok := request.Decode[input](w, r)
	if !ok {
		return
	}
	created, err := c.service.Create(r.Context(), body.Name, body.Description, body.CategoryID)
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request) {
	packageID, ok := pathID(w, r)
	if !ok {
		return
	}
	body, ok := request.Decode[input](w, r)
	if !ok {
		return
	}
	updated, err := c.service.Update(r.Context(), packageID, body.Name, body.Description, body.CategoryID)
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (c *Controller) Delete(w http.ResponseWriter, r *http.Request) {
	packageID, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := c.service.Delete(r.Context(), packageID); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	packageID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		fail(w, ErrNotFound)
		return packageID, false
	}
	return packageID, true
}

func fail(w http.ResponseWriter, err error) {
	for target, status := range map[error]int{
		ErrInvalidName:        http.StatusBadRequest,
		ErrInvalidDescription: http.StatusBadRequest,
		ErrInvalidCategory:    http.StatusBadRequest,
		ErrNameTaken:          http.StatusConflict,
		ErrInUse:              http.StatusConflict,
		ErrNotFound:           http.StatusNotFound,
		ErrNoLogoFile:         http.StatusConflict,
		ErrInvalidLogo:        http.StatusBadRequest,
	} {
		if errors.Is(err, target) {
			failure.Write(w, status, target)
			return
		}
	}
	log.Printf("pacote: %v", err)
	failure.Write(w, http.StatusInternalServerError, failure.Internal)
}
