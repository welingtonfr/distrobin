package publishkey

import (
	"context"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/failure"
)

var (
	ErrInvalidInput   = failure.New("invalid_token_input", "provide a name of up to 60 characters and a validity of 1 to 365 days")
	ErrInvalidPackage = failure.New("unknown_package", "package does not exist")
	ErrNotFound       = failure.New("token_not_found", "publish key not found")
	ErrUnauthorized   = failure.New("invalid_publish_token", "invalid, expired or revoked publish key")
)

type Store interface {
	List(ctx context.Context, packageID uuid.UUID) ([]Key, error)
	Create(ctx context.Context, t Key, hash string) error
	Revoke(ctx context.Context, keyID uuid.UUID) error
	Use(ctx context.Context, hash string) (Key, error)
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) List(ctx context.Context, packageID uuid.UUID) ([]Key, error) {
	return s.store.List(ctx, packageID)
}

func (s *Service) Create(ctx context.Context, t Key, days int, neverExpires bool) (Key, string, error) {
	t, secret, err := newKey(t, days, neverExpires)
	if err != nil {
		return Key{}, "", err
	}
	if err := s.store.Create(ctx, t, hashOf(secret)); err != nil {
		return Key{}, "", err
	}
	return t, secret, nil
}

func (s *Service) Revoke(ctx context.Context, keyID uuid.UUID) error {
	return s.store.Revoke(ctx, keyID)
}

func (s *Service) Authenticate(ctx context.Context, secret string) (Key, error) {
	if !wellFormed(secret) {
		return Key{}, ErrUnauthorized
	}
	return s.store.Use(ctx, hashOf(secret))
}
