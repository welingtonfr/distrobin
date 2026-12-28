package settings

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

func (c *Controller) Get(w http.ResponseWriter, r *http.Request) {
	reply(w, r)(c.service.Get(r.Context()))
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request) {
	body, ok := request.Decode[struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}](w, r)
	if !ok {
		return
	}
	reply(w, r)(c.service.Update(r.Context(), body.Name, body.Color))
}

func (c *Controller) LogoUpload(w http.ResponseWriter, r *http.Request) {
	link, err := c.service.LogoUploadURL(r.Context())
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusOK, map[string]string{"uploadUrl": link})
}

func (c *Controller) LogoComplete(w http.ResponseWriter, r *http.Request) {
	reply(w, r)(c.service.CompleteLogo(r.Context()))
}

func (c *Controller) LogoRemove(w http.ResponseWriter, r *http.Request) {
	reply(w, r)(c.service.RemoveLogo(r.Context()))
}

func (c *Controller) Logo(w http.ResponseWriter, r *http.Request) {
	link, err := c.service.LogoURL(r.Context())
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.Redirect(w, r, link)
}

func reply(w http.ResponseWriter, r *http.Request) func(Settings, error) {
	return func(s Settings, err error) {
		if err != nil {
			failure.Write(w, r, err)
			return
		}
		response.JSON(w, http.StatusOK, s)
	}
}
