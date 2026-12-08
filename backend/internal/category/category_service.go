package category

import (
	"context"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/id"
)

var (
	ErrInvalidName  = failure.New("invalid_name", "the name must have 1 to 100 characters")
	ErrInvalidOrder = failure.New("invalid_order", "the order must be a number from 0 to 9999")
	ErrNameTaken    = failure.New("category_name_taken", "a category with this name already exists")
	ErrNotFound     = failure.New("category_not_found", "category not found")
	ErrInUse        = failure.New("category_in_use", "the category still has packages")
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
