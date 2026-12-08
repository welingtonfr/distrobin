package pkg

import (
	"context"
	"net/http"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/id"
	"github.com/welingtonfr/distrobin/internal/core/logo"
	"github.com/welingtonfr/distrobin/internal/core/response"
)

const maxLogo = logo.MaxSize

var (
	ErrNoLogoFile  = logo.ErrNoFile
	ErrInvalidLogo = logo.ErrInvalid
)

type Files = logo.Files

func uploadKey(packageID uuid.UUID) string { return "uploads/logos/" + packageID.String() }

func (s *Service) LogoUploadURL(ctx context.Context, packageID uuid.UUID) (string, error) {
	if _, err := s.store.Find(ctx, packageID); err != nil {
		return "", err
	}
	return s.files.UploadURL(ctx, uploadKey(packageID))
}

// CompleteLogo valida o que foi enviado e grava numa chave que o link de envio não alcança.
func (s *Service) CompleteLogo(ctx context.Context, packageID uuid.UUID) (Package, error) {
	current, err := s.store.Find(ctx, packageID)
	if err != nil {
		return Package{}, err
	}
	key := "logos/" + packageID.String() + "/" + id.New().String()
	if err := logo.Publish(ctx, s.files, uploadKey(packageID), key); err != nil {
		return Package{}, err
	}
	if err := s.store.SetLogo(ctx, packageID, key); err != nil {
		logo.Remove(ctx, s.files, key)
		return Package{}, err
	}
	if current.LogoPath != "" {
		logo.Remove(ctx, s.files, current.LogoPath)
	}
	return s.store.Find(ctx, packageID)
}

func (s *Service) LogoURL(ctx context.Context, packageID uuid.UUID) (string, error) {
	p, err := s.store.Find(ctx, packageID)
	if err != nil {
		return "", err
	}
	if p.LogoPath == "" {
		return "", ErrNotFound
	}
	return s.files.ViewURL(ctx, p.LogoPath)
}

func (c *Controller) LogoUpload(w http.ResponseWriter, r *http.Request) {
	packageID, ok := pathID(w, r)
	if !ok {
		return
	}
	link, err := c.service.LogoUploadURL(r.Context(), packageID)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusOK, map[string]string{"uploadUrl": link})
}

func (c *Controller) LogoComplete(w http.ResponseWriter, r *http.Request) {
	packageID, ok := pathID(w, r)
	if !ok {
		return
	}
	updated, err := c.service.CompleteLogo(r.Context(), packageID)
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (c *Controller) Logo(w http.ResponseWriter, r *http.Request) {
	packageID, ok := pathID(w, r)
	if !ok {
		return
	}
	link, err := c.service.LogoURL(r.Context(), packageID)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, link, http.StatusFound)
}
