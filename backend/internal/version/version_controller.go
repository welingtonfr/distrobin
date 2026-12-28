package version

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"uuid"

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
	packageID, ok := pathID(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))
	page, err := c.service.List(r.Context(), packageID, onlyApproved(r), query.Get("before"), limit)
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, page)
}

func (c *Controller) Highlights(w http.ResponseWriter, r *http.Request) {
	packageID, ok := pathID(w, r)
	if !ok {
		return
	}
	versions, err := c.service.Highlights(r.Context(), packageID)
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, versions)
}

func (c *Controller) SetStable(w http.ResponseWriter, r *http.Request) {
	versionID, ok := pathID(w, r)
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
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
}

func (c *Controller) Find(w http.ResponseWriter, r *http.Request) {
	versionID, ok := pathID(w, r)
	if !ok {
		return
	}
	v, err := c.service.Find(r.Context(), versionID, onlyApproved(r))
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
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
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusCreated, map[string]any{"version": created, "uploadUrl": link})
}

func (c *Controller) Complete(w http.ResponseWriter, r *http.Request) {
	versionID, ok := pathID(w, r)
	if !ok {
		return
	}
	v, err := c.service.Complete(r.Context(), versionID)
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request) {
	versionID, ok := pathID(w, r)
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
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
}

func (c *Controller) SetStatus(w http.ResponseWriter, r *http.Request) {
	versionID, ok := pathID(w, r)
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
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
}

func (c *Controller) Delete(w http.ResponseWriter, r *http.Request) {
	versionID, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := c.service.Delete(r.Context(), versionID); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *Controller) Download(w http.ResponseWriter, r *http.Request) {
	versionID, ok := pathID(w, r)
	if !ok {
		return
	}
	link, err := c.service.DownloadURL(r.Context(), versionID, onlyApproved(r))
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, link, http.StatusFound)
}

func (c *Controller) Share(w http.ResponseWriter, r *http.Request) {
	versionID, ok := pathID(w, r)
	if !ok {
		return
	}
	share, err := c.service.Share(r.Context(), versionID, onlyApproved(r))
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, share)
}

func (c *Controller) Shared(w http.ResponseWriter, r *http.Request) {
	link, err := c.service.SharedDownloadURL(r.Context(), r.PathValue("code"))
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, link, http.StatusFound)
}

// só tester para cima vê o que não foi aprovado; na dúvida, esconde
func onlyApproved(r *http.Request) bool {
	user, _ := auth.CurrentUser(r.Context())
	return !user.Role.CanTest()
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
		ErrInvalidInput:      http.StatusBadRequest,
		ErrInvalidPackage:    http.StatusBadRequest,
		ErrTagTaken:          http.StatusConflict,
		ErrInvalidTransition: http.StatusConflict,
		ErrNoFile:            http.StatusConflict,
		ErrTooLarge:          http.StatusRequestEntityTooLarge,
		ErrNotSemver:         http.StatusBadRequest,
		ErrInvalidSignature:  http.StatusBadRequest,
		ErrSignedTag:         http.StatusConflict,
		ErrNotApproved:       http.StatusConflict,
		ErrNotFound:          http.StatusNotFound,
	} {
		if errors.Is(err, target) {
			failure.Write(w, status, target)
			return
		}
	}
	log.Printf("versão: %v", err)
	failure.Write(w, http.StatusInternalServerError, failure.Internal)
}
