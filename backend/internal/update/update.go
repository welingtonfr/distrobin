package update

import (
	"context"
	"strings"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/platform"
)

var (
	ErrUnavailable  = failure.New("updates_unavailable", "updates are not available for this package")
	ErrInvalidQuery = failure.New("invalid_update_query", "provide a valid platform, arch and current semantic version")
	ErrInvalidKey   = failure.New("invalid_public_key", "the public key must be an Ed25519 key in PEM format")

	ErrInvalidIdentifier = failure.New("invalid_identifier", "the identifier must look like com.company.app")
	ErrIdentifierTaken   = failure.New("identifier_taken", "another package already uses this identifier")
)

type Release struct {
	Version     string
	Arch        platform.Arch
	Changelog   string
	Filename    string
	StoragePath string
	SHA256      string
	Signature   string
	Size        int64
	Format      string
	Stable      bool
}

type Query struct {
	Identifier string
	Platform   platform.Platform
	Arch       platform.Arch
	Current    string
	Format     string
}

type Result struct {
	Update    bool          `json:"update"`
	Version   string        `json:"version,omitempty"`
	Changelog string        `json:"changelog,omitempty"`
	Arch      platform.Arch `json:"arch,omitempty"`
	Format    string        `json:"format,omitempty"`
	Filename  string        `json:"filename,omitempty"`
	Size      int64         `json:"size,omitempty"`
	SHA256    string        `json:"sha256,omitempty"`
	Signature string        `json:"signature,omitempty"`
	URL       string        `json:"url,omitempty"`
}

type Store interface {
	Find(ctx context.Context, identifier string) (uuid.UUID, release.Policy, error)
	SavePolicy(ctx context.Context, packageID uuid.UUID, policy release.Policy) error
	Approved(ctx context.Context, packageID uuid.UUID, p platform.Platform) ([]Release, error)
}

type Files interface {
	DownloadURL(ctx context.Context, key, filename string) (string, error)
}

type Service struct {
	store Store
	files Files
}

func NewService(store Store, files Files) *Service {
	return &Service{store: store, files: files}
}

func (s *Service) SavePolicy(ctx context.Context, packageID uuid.UUID, policy release.Policy) error {
	policy.PublicKey = strings.TrimSpace(policy.PublicKey)
	if _, ok := release.ParsePublicKey(policy.PublicKey); policy.PublicKey != "" && !ok {
		return ErrInvalidKey
	}
	policy.Identifier = strings.TrimSpace(policy.Identifier)
	if (policy.Enabled || policy.Identifier != "") && !release.ValidIdentifier(policy.Identifier) {
		return ErrInvalidIdentifier
	}
	return s.store.SavePolicy(ctx, packageID, policy)
}

func (s *Service) Check(ctx context.Context, q Query) (Result, error) {
	packageID, policy, err := s.store.Find(ctx, q.Identifier)
	if err != nil {
		return Result{}, err
	}
	if !policy.Enabled {
		return Result{}, ErrUnavailable
	}
	if !q.Platform.Valid() || !q.Arch.Valid() || !release.ValidVersion(q.Current) {
		return Result{}, ErrInvalidQuery
	}
	candidates, err := s.store.Approved(ctx, packageID, q.Platform)
	if err != nil {
		return Result{}, err
	}
	newest, found := newestFor(q, candidates)
	if !found {
		return Result{}, nil
	}
	return s.describe(ctx, q, policy, newest)
}

func newestFor(q Query, candidates []Release) (Release, bool) {
	var best Release
	found := false
	for _, c := range preferStable(q, candidates) {
		if release.Compare(c.Version, q.Current) <= 0 {
			continue
		}
		order := 1
		if found {
			order = release.Compare(c.Version, best.Version)
		}
		if order > 0 || (order == 0 && c.Arch == q.Arch) {
			best, found = c, true
		}
	}
	return best, found
}

func preferStable(q Query, candidates []Release) []Release {
	var all, stable []Release
	for _, c := range candidates {
		if !compatible(q, c) {
			continue
		}
		all = append(all, c)
		if c.Stable {
			stable = append(stable, c)
		}
	}
	if len(stable) > 0 {
		return stable
	}
	return all
}

func compatible(q Query, c Release) bool {
	return (q.Format == "" || c.Format == q.Format) &&
		(c.Arch == q.Arch || c.Arch == platform.Universal) &&
		release.ValidVersion(c.Version) &&
		(!release.Prerelease(c.Version) || release.Prerelease(q.Current))
}

func (s *Service) describe(ctx context.Context, q Query, policy release.Policy, r Release) (Result, error) {
	result := Result{Update: true, Version: r.Version, Changelog: r.Changelog}
	artifact := release.Artifact{
		Identifier: policy.Identifier, Version: r.Version, Platform: string(q.Platform), Arch: string(r.Arch), SHA256: r.SHA256,
	}
	if !release.Verify(policy.PublicKey, artifact, r.Signature) {
		return result, nil
	}
	link, err := s.files.DownloadURL(ctx, r.StoragePath, r.Filename)
	if err != nil {
		return Result{}, err
	}
	result.Arch, result.Format, result.Filename, result.Size = r.Arch, r.Format, r.Filename, r.Size
	result.SHA256, result.Signature, result.URL = r.SHA256, r.Signature, link
	return result, nil
}
