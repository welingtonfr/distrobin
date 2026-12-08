package category

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/id"
)

var (
	ErrInvalidName  = errors.New("o nome deve ter de 1 a 100 caracteres")
	ErrInvalidOrder = errors.New("a ordem deve ser um número de 0 a 9999")
	ErrNameTaken    = errors.New("já existe uma categoria com esse nome")
	ErrNotFound     = errors.New("categoria não encontrada")
	ErrInUse        = errors.New("a categoria ainda tem pacotes")
)

type Store interface {
	List(ctx context.Context) ([]Category, error)
	Find(ctx context.Context, categoryID uuid.UUID) (Category, error)
	Create(ctx context.Context, c Category) error
	Update(ctx context.Context, c Category) error
	Delete(ctx context.Context, categoryID uuid.UUID) error
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) List(ctx context.Context) ([]Category, error) {
	return s.store.List(ctx)
}

func (s *Service) Find(ctx context.Context, categoryID uuid.UUID) (Category, error) {
	return s.store.Find(ctx, categoryID)
}

func (s *Service) Create(ctx context.Context, name string, order int) (Category, error) {
	c, err := newCategory(id.New(), name, order)
	if err != nil {
		return c, err
	}
	if err := s.store.Create(ctx, c); err != nil {
		return c, err
	}
	return s.store.Find(ctx, c.ID)
}

func (s *Service) Update(ctx context.Context, categoryID uuid.UUID, name string, order int) (Category, error) {
	c, err := newCategory(categoryID, name, order)
	if err != nil {
		return c, err
	}
	if err := s.store.Update(ctx, c); err != nil {
		return c, err
	}
	return s.store.Find(ctx, c.ID)
}

func (s *Service) Delete(ctx context.Context, categoryID uuid.UUID) error {
	return s.store.Delete(ctx, categoryID)
}

func newCategory(categoryID uuid.UUID, name string, order int) (Category, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return Category{}, ErrInvalidName
	}
	if order < 0 || order > 9999 {
		return Category{}, ErrInvalidOrder
	}
	return Category{ID: categoryID, Name: name, Order: order}, nil
}
