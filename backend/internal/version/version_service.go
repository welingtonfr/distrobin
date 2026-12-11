package version

import (
	"cmp"
	"context"
	"errors"
	"log"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/id"
	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/core/storage"
	"github.com/welingtonfr/distrobin/internal/platform"
)

var (
	ErrInvalidInput      = failure.New("invalid_version", "provide a tag (up to 50 characters), a valid platform, a file name and a changelog of up to 10000 characters")
	ErrInvalidPackage    = failure.New("unknown_package", "package does not exist")
	ErrTagTaken          = failure.New("tag_taken", "this tag already exists for the package on this platform and architecture")
	ErrNotFound          = failure.New("version_not_found", "version not found")
	ErrNoFile            = failure.New("file_missing", "upload the file before confirming")
	ErrTooLarge          = failure.New("file_too_large", "file too large")
	ErrInvalidTransition = failure.New("invalid_transition", "status change not allowed")
	ErrNotSemver         = failure.New("not_semver", "packages with updates enabled need a semantic version tag, such as 1.2.0")
	ErrInvalidSignature  = failure.New("invalid_signature", "the signature does not match the file and the package public key")
	ErrSignedTag         = failure.New("signed_tag", "the tag of a signed version cannot change")
)

var validFormat = regexp.MustCompile(`^[a-z0-9]{1,16}$`)

const (
	defaultPage = 50
	maxPage     = 100
)

// shortcut: limite fixo de 500 MB, virar configuração se algum binário passar disso
const maxSize = 500 << 20

// Store: Create devolve ErrTagTaken e ErrInvalidPackage; UpdateStatus e MarkUploaded só gravam se o status não tiver mudado.
type Store interface {
	List(ctx context.Context, packageID uuid.UUID, onlyApproved bool, before string, limit int) ([]Version, error)
	Find(ctx context.Context, versionID uuid.UUID) (Version, error)
	Create(ctx context.Context, v Version) error
	Update(ctx context.Context, v Version) error
	UpdateStatus(ctx context.Context, versionID uuid.UUID, from, to Status) error
	MarkUploaded(ctx context.Context, v Version) error
	FindByTag(ctx context.Context, packageID uuid.UUID, p platform.Platform, a platform.Arch, format, tag string) (Version, error)
	Resume(ctx context.Context, v Version) error
	Delete(ctx context.Context, versionID uuid.UUID) error
	UpdatePolicy(ctx context.Context, packageID uuid.UUID) (release.Policy, error)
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
	shareKey []byte
}

func NewService(store Store, files Files) *Service {
	return &Service{store: store, files: files}
}

func (s *Service) List(ctx context.Context, packageID uuid.UUID, onlyApproved bool, before string, limit int) (Page, error) {
	if before != "" {
		if _, err := uuid.Parse(before); err != nil {
			return Page{}, ErrInvalidInput
		}
	}
	if limit < 1 || limit > maxPage {
		limit = defaultPage
	}
	rows, err := s.store.List(ctx, packageID, onlyApproved, before, limit+1)
	if err != nil {
		return Page{}, err
	}
	return paginate(rows, limit), nil
}

type Page struct {
	Items []Version `json:"items"`
	Next  string    `json:"next,omitempty"`
}

func paginate(rows []Version, limit int) Page {
	page := Page{Items: []Version{}}
	tags, current := 0, ""
	for _, v := range rows {
		if tags == 0 || v.Tag != current {
			tags, current = tags+1, v.Tag
		}
		if tags > limit {
			page.Next = page.Items[len(page.Items)-1].ID.String()
			break
		}
		page.Items = append(page.Items, v)
	}
	return page
}

func (s *Service) Find(ctx context.Context, versionID uuid.UUID, onlyApproved bool) (Version, error) {
	v, err := s.store.Find(ctx, versionID)
	if err == nil && onlyApproved && v.Status != Approved {
		return Version{}, ErrNotFound
	}
	return v, err
}

func (s *Service) Create(ctx context.Context, v Version) (Version, string, error) {
	v.Tag = strings.TrimSpace(v.Tag)
	v.Filename = cleanName(v.Filename)
	v.Arch = cmp.Or(v.Arch, platform.Universal)
	v.Format = formatOf(v.Filename)
	if !validText(v.Tag, v.Changelog) || !v.Platform.Valid() || !v.Arch.Valid() ||
		v.Filename == "." || v.Filename == ".." || v.Filename == "/" {
		return Version{}, "", ErrInvalidInput
	}
	if _, err := s.checkTag(ctx, v.PackageID, v.Tag); err != nil {
		return Version{}, "", err
	}
	v.ID, v.Status = id.New(), Uploading
	v.StoragePath = "uploads/" + v.ID.String() + "/" + v.Filename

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
	policy, err := s.store.UpdatePolicy(ctx, packageID)
	if err == nil && policy.Enabled && !release.ValidVersion(tag) {
		return policy, ErrNotSemver
	}
	return policy, err
}

func (s *Service) Complete(ctx context.Context, versionID uuid.UUID) (Version, error) {
	return s.CompleteSigned(ctx, versionID, "")
}

func (s *Service) CompleteSigned(ctx context.Context, versionID uuid.UUID, signature string) (Version, error) {
	v, err := s.store.Find(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	if v.Status != Uploading {
		return Version{}, ErrInvalidTransition
	}
	final := "versions/" + v.ID.String() + "/" + id.New().String() + "/" + v.Filename
	size, err := s.files.Copy(ctx, v.StoragePath, final)
	if errors.Is(err, storage.ErrNotFound) {
		return Version{}, ErrNoFile
	}
	if err != nil {
		return Version{}, err
	}
	if size <= 0 || size > maxSize {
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
		policy, err := s.store.UpdatePolicy(ctx, v.PackageID)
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
		if v.Signature != "" {
			return Version{}, ErrSignedTag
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

func cleanName(name string) string {
	return path.Base(strings.ReplaceAll(name, `\`, "/"))
}

func formatOf(filename string) string {
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(cleanName(filename)), "."))
	if validFormat.MatchString(ext) {
		return ext
	}
	return ""
}

func validText(tag, changelog string) bool {
	return tag != "" && utf8.RuneCountInString(tag) <= 50 && utf8.RuneCountInString(changelog) <= 10000
}
