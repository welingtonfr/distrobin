package token

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/id"
)

type Token struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	PackageID   uuid.UUID  `json:"packageId"`
	CreatedBy   uuid.UUID  `json:"createdBy"`
	AutoApprove bool       `json:"autoApprove"`
	ExpiresAt   time.Time  `json:"expiresAt"`
	LastUsedAt  *time.Time `json:"lastUsedAt"`
}

var (
	ErrInvalidInput   = failure.New("invalid_token_input", "provide a name of up to 60 characters and a validity of 1 to 365 days")
	ErrInvalidPackage = failure.New("unknown_package", "package does not exist")
	ErrNotFound       = failure.New("token_not_found", "token not found")
	ErrUnauthorized   = failure.New("invalid_publish_token", "invalid, expired or revoked publish token")
)

type Store interface {
	List(ctx context.Context, packageID uuid.UUID) ([]Token, error)
	Create(ctx context.Context, t Token, hash string) error
	Revoke(ctx context.Context, tokenID uuid.UUID) error
	Use(ctx context.Context, hash string) (Token, error)
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

const prefix = "dbp_"

func hashOf(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func (s *Service) List(ctx context.Context, packageID uuid.UUID) ([]Token, error) {
	return s.store.List(ctx, packageID)
}

func (s *Service) Create(ctx context.Context, t Token, days int) (Token, string, error) {
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" || utf8.RuneCountInString(t.Name) > 60 || days < 1 || days > 365 {
		return Token{}, "", ErrInvalidInput
	}
	t.ID = id.New()
	t.ExpiresAt = time.Now().AddDate(0, 0, days).UTC()
	secret := prefix + rand.Text() + rand.Text()
	if err := s.store.Create(ctx, t, hashOf(secret)); err != nil {
		return Token{}, "", err
	}
	return t, secret, nil
}

func (s *Service) Revoke(ctx context.Context, tokenID uuid.UUID) error {
	return s.store.Revoke(ctx, tokenID)
}

func (s *Service) Authenticate(ctx context.Context, secret string) (Token, error) {
	if !strings.HasPrefix(secret, prefix) {
		return Token{}, ErrUnauthorized
	}
	return s.store.Use(ctx, hashOf(secret))
}
