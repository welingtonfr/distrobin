package pkg

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/id"
)

var (
	ErrInvalidName     = errors.New("o nome deve ter de 1 a 100 caracteres")
	ErrInvalidCategory = errors.New("categoria inexistente")
	ErrNameTaken       = errors.New("já existe um pacote com esse nome")
	ErrNotFound        = errors.New("pacote não encontrado")
	ErrInUse           = errors.New("o pacote ainda tem versões")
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

func (s *Service) Create(ctx context.Context, name string, categoryID uuid.UUID) (Package, error) {
	p, err := newPackage(id.New(), name, categoryID)
	if err != nil {
		return p, err
	}
	if err := s.store.Create(ctx, p); err != nil {
		return p, err
	}
	return s.store.Find(ctx, p.ID)
}

func (s *Service) Update(ctx context.Context, packageID uuid.UUID, name string, categoryID uuid.UUID) (Package, error) {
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

func newPackage(packageID uuid.UUID, name string, categoryID uuid.UUID) (Package, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return Package{}, ErrInvalidName
	}
	if categoryID == uuid.Nil() {
		return Package{}, ErrInvalidCategory
	}
	return Package{ID: packageID, Name: name, CategoryID: categoryID}, nil
}
