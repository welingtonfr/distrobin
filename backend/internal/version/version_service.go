package version

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/id"
	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/core/storage"
	"github.com/welingtonfr/distrobin/internal/platform"
)

var (
	ErrInvalidInput      = failure.New("invalid_version", "provide a tag (up to 50 characters), a valid platform, a file name and a changelog of up to 10000 characters", http.StatusBadRequest)
	ErrTagTaken          = failure.New("tag_taken", "this tag already exists for the package on this platform and architecture", http.StatusConflict)
	ErrNotFound          = failure.New("version_not_found", "version not found", http.StatusNotFound)
	ErrNoFile            = failure.New("file_missing", "upload the file before confirming", http.StatusConflict)
	ErrTooLarge          = failure.New("file_too_large", "file too large", http.StatusRequestEntityTooLarge)
	ErrInvalidTransition = failure.New("invalid_transition", "status change not allowed", http.StatusConflict)
	ErrNotSemver         = failure.New("not_semver", "packages with updates enabled need a semantic version tag, such as 1.2.0", http.StatusBadRequest)
	ErrInvalidSignature  = failure.New("invalid_signature", "the signature does not match the file and the package public key", http.StatusBadRequest)
	ErrSignedTag         = failure.New("signed_tag", "the tag of a signed version cannot change", http.StatusConflict)
	ErrNotApproved       = failure.New("not_approved", "only an approved version can be marked as stable", http.StatusConflict)
)

type Store interface {
	List(ctx context.Context, packageID uuid.UUID, onlyApproved bool, before string, limit int) ([]Version, error)
	Find(ctx context.Context, versionID uuid.UUID) (Version, error)
	Highlights(ctx context.Context, packageID uuid.UUID) ([]Version, error)
	SetStable(ctx context.Context, v Version, stable bool) error
	Create(ctx context.Context, v Version) error
	Update(ctx context.Context, v Version) error
	UpdateStatus(ctx context.Context, versionID uuid.UUID, from, to Status) error
	MarkUploaded(ctx context.Context, v Version) error
	FindByTag(ctx context.Context, packageID uuid.UUID, p platform.Platform, a platform.Arch, format, tag string) (Version, error)
	Resume(ctx context.Context, v Version) error
	Delete(ctx context.Context, versionID uuid.UUID) error
}

type Policies interface {
	Policy(ctx context.Context, packageID uuid.UUID) (release.Policy, error)
}

type Files interface {
	UploadURL(ctx context.Context, key string) (string, error)
	Copy(ctx context.Context, from, to string) (int64, error)
	Remove(ctx context.Context, key string) error
	DownloadURL(ctx context.Context, key, filename string) (string, error)
	SHA256(ctx context.Context, key string) (string, error)
}

type Service struct {
	store    Store
	files    Files
	policies Policies
	shareKey []byte
}

func NewService(store Store, files Files, policies Policies, secret []byte) *Service {
	return &Service{store: store, files: files, policies: policies, shareKey: shareKey(secret)}
}

func (s *Service) Find(ctx context.Context, versionID uuid.UUID, onlyApproved bool) (Version, error) {
	v, err := s.store.Find(ctx, versionID)
	if err == nil && !v.visibleTo(onlyApproved) {
		return Version{}, ErrNotFound
	}
	return v, err
}

func (s *Service) Create(ctx context.Context, v Version) (Version, string, error) {
	if err := v.normalize(); err != nil {
		return Version{}, "", err
	}
	if _, err := s.checkTag(ctx, v.PackageID, v.Tag); err != nil {
		return Version{}, "", err
	}
	v.ID, v.Status = id.New(), Uploading
	v.StoragePath = v.uploadPath(v.Filename)

	link, err := s.files.UploadURL(ctx, v.StoragePath)
	if err != nil {
		return Version{}, "", err
	}
	if err := s.store.Create(ctx, v); err != nil {
		return Version{}, "", err
	}
	v, err = s.store.Find(ctx, v.ID)
	return v, link, err
}

func (s *Service) checkTag(ctx context.Context, packageID uuid.UUID, tag string) (release.Policy, error) {
	policy, err := s.policies.Policy(ctx, packageID)
	if err == nil && policy.Enabled && !release.ValidVersion(tag) {
		return policy, ErrNotSemver
	}
	return policy, err
}

func (s *Service) Complete(ctx context.Context, versionID uuid.UUID, signature string) (Version, error) {
	v, err := s.store.Find(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	if v.Status != Uploading {
		return Version{}, ErrInvalidTransition
	}
	final := v.storedPath()
	size, err := s.files.Copy(ctx, v.StoragePath, final)
	if errors.Is(err, storage.ErrNotFound) {
		return Version{}, ErrNoFile
	}
	if err != nil {
		return Version{}, err
	}
	if !validSize(size) {
		s.removeFile(ctx, final)
		s.removeFile(ctx, v.StoragePath)
		return Version{}, ErrTooLarge
	}
	upload := v.StoragePath
	v.StoragePath, v.Size, v.Signature = final, size, signature
	if err := s.seal(ctx, v); err != nil {
		s.removeFile(ctx, final)
		return Version{}, err
	}
	s.removeFile(ctx, upload)
	return s.store.Find(ctx, v.ID)
}

func (s *Service) seal(ctx context.Context, v Version) error {
	sum, err := s.files.SHA256(ctx, v.StoragePath)
	if err != nil {
		return err
	}
	v.SHA256 = sum
	if v.Signature != "" {
		policy, err := s.policies.Policy(ctx, v.PackageID)
		if err != nil {
			return err
		}
		artifact := release.Artifact{
			Identifier: policy.Identifier, Version: v.Tag, Platform: string(v.Platform), Arch: string(v.Arch), SHA256: v.SHA256,
		}
		if !release.Verify(policy.PublicKey, artifact, v.Signature) {
			return ErrInvalidSignature
		}
	}
	return s.store.MarkUploaded(ctx, v)
}

func (s *Service) Update(ctx context.Context, versionID uuid.UUID, tag, changelog string) (Version, error) {
	tag = strings.TrimSpace(tag)
	if !validText(tag, changelog) {
		return Version{}, ErrInvalidInput
	}
	v, err := s.store.Find(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	if tag != v.Tag {
		if err := v.canRetag(); err != nil {
			return Version{}, err
		}
		if _, err := s.checkTag(ctx, v.PackageID, tag); err != nil {
			return Version{}, err
		}
	}
	v.Tag, v.Changelog = tag, changelog
	if err := s.store.Update(ctx, v); err != nil {
		return Version{}, err
	}
	return s.store.Find(ctx, versionID)
}

func (s *Service) SetStatus(ctx context.Context, versionID uuid.UUID, next Status) (Version, error) {
	v, err := s.store.Find(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	from := v.Status
	if err := v.UpdateStatus(next); err != nil {
		return Version{}, ErrInvalidTransition
	}
	if err := s.store.UpdateStatus(ctx, versionID, from, next); err != nil {
		return Version{}, err
	}
	return s.store.Find(ctx, versionID)
}

func (s *Service) Highlights(ctx context.Context, packageID uuid.UUID) ([]Version, error) {
	return s.store.Highlights(ctx, packageID)
}

func (s *Service) SetStable(ctx context.Context, versionID uuid.UUID, stable bool) (Version, error) {
	v, err := s.store.Find(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	if stable && v.Status != Approved {
		return Version{}, ErrNotApproved
	}
	if err := s.store.SetStable(ctx, v, stable); err != nil {
		return Version{}, err
	}
	return s.store.Find(ctx, versionID)
}

func (s *Service) Delete(ctx context.Context, versionID uuid.UUID) error {
	v, err := s.store.Find(ctx, versionID)
	if err != nil {
		return err
	}
	if err := s.store.Delete(ctx, versionID); err != nil {
		return err
	}
	if v.StoragePath != "" {
		s.removeFile(ctx, v.StoragePath)
	}
	return nil
}

func (s *Service) DownloadURL(ctx context.Context, versionID uuid.UUID, onlyApproved bool) (string, error) {
	v, err := s.Find(ctx, versionID, onlyApproved)
	if err != nil {
		return "", err
	}
	if v.Status == Uploading {
		return "", ErrNotFound
	}
	return s.files.DownloadURL(ctx, v.StoragePath, v.Filename)
}

func (s *Service) removeFile(ctx context.Context, key string) {
	if err := s.files.Remove(context.WithoutCancel(ctx), key); err != nil {
		log.Printf("remover %s: %v", key, err)
	}
}
