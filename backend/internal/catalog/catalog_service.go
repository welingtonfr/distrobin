package catalog

import (
	"context"
	"errors"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/category"
	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/pkg"
	"github.com/welingtonfr/distrobin/internal/version"
)

var (
	ErrUnavailable = failure.New("catalog_unavailable", "embedding is not enabled")
	ErrNotFound    = failure.New("package_not_found", "package not found")
)

type Packages interface {
	List(ctx context.Context) ([]pkg.Package, error)
	Find(ctx context.Context, packageID uuid.UUID) (pkg.Package, error)
}

type Categories interface {
	List(ctx context.Context) ([]category.Category, error)
}

type Versions interface {
	Find(ctx context.Context, versionID uuid.UUID) (version.Version, error)
	Highlights(ctx context.Context, packageID uuid.UUID) ([]version.Version, error)
}

type Files interface {
	DownloadURL(ctx context.Context, key, filename string) (string, error)
	ViewURL(ctx context.Context, key string) (string, error)
}

type Service struct {
	packages   Packages
	categories Categories
	versions   Versions
	files      Files
}

func (s *Service) Packages(ctx context.Context) ([]Package, error) {
	packages, err := s.packages.List(ctx)
	if err != nil {
		return nil, err
	}
	categories, err := s.categories.List(ctx)
	if err != nil {
		return nil, err
	}
	return listed(packages, categories), nil
}

func (s *Service) published(ctx context.Context, packageID uuid.UUID) (pkg.Package, error) {
	found, err := s.packages.Find(ctx, packageID)
	if errors.Is(err, pkg.ErrNotFound) || (err == nil && found.LatestTag == "") {
		return pkg.Package{}, ErrNotFound
	}
	return found, err
}

func (s *Service) Package(ctx context.Context, packageID uuid.UUID) (Package, error) {
	found, err := s.published(ctx, packageID)
	if err != nil {
		return Package{}, err
	}
	return publicPackage(found, ""), nil
}

func (s *Service) Builds(ctx context.Context, packageID uuid.UUID) ([]Build, error) {
	if _, err := s.published(ctx, packageID); err != nil {
		return nil, err
	}
	versions, err := s.versions.Highlights(ctx, packageID)
	if err != nil {
		return nil, err
	}
	builds := []Build{}
	for _, v := range versions {
		builds = append(builds, publicBuild(v))
	}
	return builds, nil
}

func (s *Service) LogoURL(ctx context.Context, packageID uuid.UUID) (string, error) {
	found, err := s.published(ctx, packageID)
	if err != nil {
		return "", err
	}
	if found.LogoPath == "" {
		return "", ErrNotFound
	}
	return s.files.ViewURL(ctx, found.LogoPath)
}

func (s *Service) DownloadURL(ctx context.Context, versionID uuid.UUID) (string, error) {
	v, err := s.versions.Find(ctx, versionID)
	if errors.Is(err, version.ErrNotFound) || (err == nil && v.Status != version.Approved) {
		return "", version.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return s.files.DownloadURL(ctx, v.StoragePath, v.Filename)
}
