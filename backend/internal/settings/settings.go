// Package settings guarda a marca da instalação (white-label).
package settings

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/id"
	"github.com/welingtonfr/distrobin/internal/core/logo"
)

// Settings: campo vazio significa "usar o padrão do front".
type Settings struct {
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	LogoPath  string    `json:"-"`
	HasLogo   bool      `json:"hasLogo"`
	UpdatedAt time.Time `json:"updatedAt"`
}

var (
	ErrInvalidInput = failure.New("invalid_settings", "the name can have up to 40 characters and the color must be in the #RRGGBB format")
	ErrNoLogo       = failure.New("no_logo", "no logo configured")
)

// só hexadecimal: o valor vira CSS no navegador de todo mundo
var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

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
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > 40 || (color != "" && !hexColor.MatchString(color)) {
		return Settings{}, ErrInvalidInput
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
	key := "brand/" + id.New().String()
	if err := logo.Publish(ctx, s.files, uploadKey, key); err != nil {
		return Settings{}, err
	}
	return s.replaceLogo(ctx, key)
}

func (s *Service) RemoveLogo(ctx context.Context) (Settings, error) {
	return s.replaceLogo(ctx, "")
}

func (s *Service) replaceLogo(ctx context.Context, key string) (Settings, error) {
	current, err := s.store.Get(ctx)
	if err != nil {
		return Settings{}, err
	}
	if err := s.store.SetLogo(ctx, key); err != nil {
		return Settings{}, err
	}
	if current.LogoPath != "" {
		logo.Remove(ctx, s.files, current.LogoPath)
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
