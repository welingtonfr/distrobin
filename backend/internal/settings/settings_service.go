package settings

import (
	"context"
	"net/http"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/id"
	"github.com/welingtonfr/distrobin/internal/core/logo"
)

var (
	ErrInvalidInput = failure.New("invalid_settings", "the name can have up to 40 characters and the color must be in the #RRGGBB format", http.StatusBadRequest)
	ErrNoLogo       = failure.New("no_logo", "no logo configured", http.StatusNotFound)
)

type Store interface {
	Get(ctx context.Context) (Settings, error)
	Save(ctx context.Context, name, color string) error
	SetLogo(ctx context.Context, key string) error
}

type Service struct {
	store Store
	files logo.Files
}

func NewService(store Store, files logo.Files) *Service {
	return &Service{store: store, files: files}
}

func (s *Service) Get(ctx context.Context) (Settings, error) {
	return s.store.Get(ctx)
}

func (s *Service) Update(ctx context.Context, name, color string) (Settings, error) {
	name, err := cleanBrand(name, color)
	if err != nil {
		return Settings{}, err
	}
	if err := s.store.Save(ctx, name, color); err != nil {
		return Settings{}, err
	}
	return s.store.Get(ctx)
}

const uploadKey = "uploads/brand-logo"

func (s *Service) LogoUploadURL(ctx context.Context) (string, error) {
	return s.files.UploadURL(ctx, uploadKey)
}

func (s *Service) CompleteLogo(ctx context.Context) (Settings, error) {
	current, err := s.store.Get(ctx)
	if err != nil {
		return Settings{}, err
	}
	if err := logo.Complete(ctx, s.files, uploadKey, "brand/"+id.New().String(), current.LogoPath, s.store.SetLogo); err != nil {
		return Settings{}, err
	}
	return s.store.Get(ctx)
}

func (s *Service) RemoveLogo(ctx context.Context) (Settings, error) {
	current, err := s.store.Get(ctx)
	if err != nil {
		return Settings{}, err
	}
	if err := logo.Replace(ctx, s.files, current.LogoPath, "", s.store.SetLogo); err != nil {
		return Settings{}, err
	}
	return s.store.Get(ctx)
}

func (s *Service) LogoURL(ctx context.Context) (string, error) {
	current, err := s.store.Get(ctx)
	if err != nil {
		return "", err
	}
	if current.LogoPath == "" {
		return "", ErrNoLogo
	}
	return s.files.ViewURL(ctx, current.LogoPath)
}
