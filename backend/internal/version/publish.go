package version

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"strings"

	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/id"
	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/request"
	"github.com/welingtonfr/distrobin/internal/core/response"
	"github.com/welingtonfr/distrobin/internal/platform"
	"github.com/welingtonfr/distrobin/internal/token"
)

func (s *Service) Publish(ctx context.Context, v Version) (Version, string, error) {
	created, link, err := s.Create(ctx, v)
	if !errors.Is(err, ErrTagTaken) {
		return created, link, err
	}
	existing, findErr := s.store.FindByTag(ctx, v.PackageID, v.Platform, cmp.Or(v.Arch, platform.Universal), strings.ToLower(strings.TrimSpace(v.Format)), v.Tag)
	if findErr != nil || existing.Status != Uploading || existing.TokenID == "" {
		return Version{}, "", err
	}
	existing.StoragePath = "uploads/" + existing.ID.String() + "/" + id.New().String()
	existing.Filename, existing.Changelog = cleanName(v.Filename), v.Changelog
	existing.TokenID, existing.UploadedBy = v.TokenID, v.UploadedBy
	link, err = s.files.UploadURL(ctx, existing.StoragePath)
	if err != nil {
		return Version{}, "", err
	}
	if err := s.store.Resume(ctx, existing); err != nil {
		return Version{}, "", err
	}
	return existing, link, nil
}

func (s *Service) Identifier(ctx context.Context, packageID uuid.UUID) (string, error) {
	policy, err := s.store.UpdatePolicy(ctx, packageID)
	return policy.Identifier, err
}

func (s *Service) CompletePublish(ctx context.Context, versionID uuid.UUID, t token.Token, signature string) (Version, error) {
	v, err := s.store.Find(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	if v.PackageID != t.PackageID || v.TokenID != t.ID.String() {
		return Version{}, ErrNotFound
	}
	done, err := s.CompleteSigned(ctx, versionID, signature)
	if err != nil || !t.AutoApprove {
		return done, err
	}
	policy, err := s.store.UpdatePolicy(ctx, t.PackageID)
	if err != nil || policy.Enabled {
		return done, err
	}
	return s.SetStatus(ctx, versionID, Approved)
}

func (c *Controller) Publish(w http.ResponseWriter, r *http.Request) {
	t, ok := token.Current(r.Context())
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
		Format    string            `json:"format"`
	}](w, r)
	if !ok {
		return
	}
	v, link, err := c.service.Publish(r.Context(), Version{
		Tag: body.Tag, Platform: body.Platform, Changelog: body.Changelog, Filename: body.Filename, Arch: body.Arch, Format: body.Format,
		PackageID: t.PackageID, UploadedBy: t.CreatedBy, TokenID: t.ID.String(),
	})
	if err != nil {
		fail(w, err)
		return
	}
	identifier, err := c.service.Identifier(r.Context(), t.PackageID)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, http.StatusCreated, map[string]any{"version": v, "uploadUrl": link, "identifier": identifier})
}

func (c *Controller) PublishComplete(w http.ResponseWriter, r *http.Request) {
	versionID, ok := pathID(w, r)
	if !ok {
		return
	}
	t, ok := token.Current(r.Context())
	if !ok {
		failure.Write(w, http.StatusUnauthorized, failure.Unauthenticated)
		return
	}
	var body struct {
		Signature string `json:"signature"`
	}
	if r.ContentLength != 0 {
		if body, ok = request.Decode[struct {
			Signature string `json:"signature"`
		}](w, r); !ok {
			return
		}
	}
	v, err := c.service.CompletePublish(r.Context(), versionID, t, body.Signature)
	if err != nil {
		fail(w, err)
		return
	}
	response.JSON(w, http.StatusOK, v)
}
