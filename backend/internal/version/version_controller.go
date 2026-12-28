package version

import (
	"net/http"
	"strconv"

	"github.com/welingtonfr/distrobin/internal/auth"
	"github.com/welingtonfr/distrobin/internal/core/failure"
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

func (c *Controller) List(w http.ResponseWriter, r *http.Request) {
	packageID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))
	page, err := c.service.List(r.Context(), packageID, onlyApproved(r), query.Get("before"), limit)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, page)
}

func (c *Controller) Highlights(w http.ResponseWriter, r *http.Request) {
	packageID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	versions, err := c.service.Highlights(r.Context(), packageID)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, versions)
}

func (c *Controller) SetStable(w http.ResponseWriter, r *http.Request) {
	versionID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	body, ok := request.Decode[struct {
		Stable bool `json:"stable"`
	}](w, r)
	if !ok {
		return
	}
	v, err := c.service.SetStable(r.Context(), versionID, body.Stable)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
}

func (c *Controller) Find(w http.ResponseWriter, r *http.Request) {
	versionID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	v, err := c.service.Find(r.Context(), versionID, onlyApproved(r))
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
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
		Tag       string            `json:"tag"`
		Platform  platform.Platform `json:"platform"`
		Changelog string            `json:"changelog"`
		Filename  string            `json:"filename"`
		Arch      platform.Arch     `json:"arch"`
	}](w, r)
	if !ok {
		return
	}
	created, link, err := c.service.Create(r.Context(), Version{
		Tag:        body.Tag,
		Platform:   body.Platform,
		Changelog:  body.Changelog,
		Filename:   body.Filename,
		PackageID:  packageID,
		UploadedBy: user.ID,
		Arch:       body.Arch,
	})
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusCreated, map[string]any{"version": created, "uploadUrl": link})
}

func (c *Controller) Complete(w http.ResponseWriter, r *http.Request) {
	versionID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	v, err := c.service.Complete(r.Context(), versionID, "")
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request) {
	versionID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	body, ok := request.Decode[struct {
		Tag       string `json:"tag"`
		Changelog string `json:"changelog"`
	}](w, r)
	if !ok {
		return
	}
	v, err := c.service.Update(r.Context(), versionID, body.Tag, body.Changelog)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
}

func (c *Controller) SetStatus(w http.ResponseWriter, r *http.Request) {
	versionID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	body, ok := request.Decode[struct {
		Status Status `json:"status"`
	}](w, r)
	if !ok {
		return
	}
	v, err := c.service.SetStatus(r.Context(), versionID, body.Status)
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
}

func (c *Controller) Delete(w http.ResponseWriter, r *http.Request) {
	versionID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	if err := c.service.Delete(r.Context(), versionID); err != nil {
		failure.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *Controller) Download(w http.ResponseWriter, r *http.Request) {
	versionID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	link, err := c.service.DownloadURL(r.Context(), versionID, onlyApproved(r))
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.Redirect(w, r, link)
}

func (c *Controller) Share(w http.ResponseWriter, r *http.Request) {
	versionID, ok := request.ID(w, r, ErrNotFound)
	if !ok {
		return
	}
	share, err := c.service.Share(r.Context(), versionID, onlyApproved(r))
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, share)
}

func (c *Controller) Shared(w http.ResponseWriter, r *http.Request) {
	link, err := c.service.SharedDownloadURL(r.Context(), r.PathValue("code"))
	if err != nil {
		failure.Write(w, r, err)
		return
	}
	response.Redirect(w, r, link)
}

func onlyApproved(r *http.Request) bool {
	user, _ := auth.CurrentUser(r.Context())
	return !user.Role.CanTest()
}
