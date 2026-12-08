package pkg

import (
	"context"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/id"
)

var (
	ErrInvalidName     = failure.New("invalid_name", "the name must have 1 to 100 characters")
	ErrInvalidCategory = failure.New("unknown_category", "category does not exist")
	ErrNameTaken       = failure.New("package_name_taken", "a package with this name already exists")
	ErrNotFound        = failure.New("package_not_found", "package not found")
	ErrInUse           = failure.New("package_in_use", "the package still has versions")
)

// Store: Create e Update devolvem ErrNameTaken e ErrInvalidCategory; Find, Update e Delete devolvem ErrNotFound.
type Store interface {
	List(ctx context.Context) ([]Package, error)
	Find(ctx context.Context, packageID uuid.UUID) (Package, error)
	Create(ctx context.Context, p Package) error
	Update(ctx context.Context, p Package) error
	Delete(ctx context.Context, packageID uuid.UUID) error
	SetLogo(ctx context.Context, packageID uuid.UUID, key string) error
}

type Service struct {
	store Store
	files Files
}

func NewService(store Store, files Files) *Service {
	return &Service{store: store, files: files}
}

func (s *Service) List(ctx context.Context) ([]Package, error) {
	return s.store.List(ctx)
}

func (s *Service) Find(ctx context.Context, packageID uuid.UUID) (Package, error) {
	return s.store.Find(ctx, packageID)
}

func (s *Service) Create(ctx context.Context, name string, categoryID *uuid.UUID) (Package, error) {
	p, err := newPackage(id.New(), name, categoryID)
	if err != nil {
		return p, err
	}
	if err := s.store.Create(ctx, p); err != nil {
		return p, err
	}
	return s.store.Find(ctx, p.ID)
}

func (s *Service) Update(ctx context.Context, packageID uuid.UUID, name string, categoryID *uuid.UUID) (Package, error) {
	p, err := newPackage(packageID, name, categoryID)
	if err != nil {
		return p, err
	}
	if err := s.store.Update(ctx, p); err != nil {
		return p, err
	}
	return s.store.Find(ctx, p.ID)
}

func (s *Service) Delete(ctx context.Context, packageID uuid.UUID) error {
	return s.store.Delete(ctx, packageID)
}

func newPackage(packageID uuid.UUID, name string, categoryID *uuid.UUID) (Package, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return Package{}, ErrInvalidName
	}
	if categoryID != nil && *categoryID == uuid.Nil() {
		return Package{}, ErrInvalidCategory
	}
	return Package{ID: packageID, Name: name, CategoryID: categoryID}, nil
}
