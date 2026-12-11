package auth

import (
	"context"
	"uuid"

	"github.com/alexedwards/argon2id"
)

type UserStore interface {
	Create(ctx context.Context, user User) error
	FindByEmail(ctx context.Context, email string) (User, error)
	FindByID(ctx context.Context, userID uuid.UUID) (User, error)
	List(ctx context.Context, limit, offset int) ([]User, int, error)
	UpdateRole(ctx context.Context, userID uuid.UUID, role Role) error
	UpdatePassword(ctx context.Context, userID uuid.UUID, hash string) error
	Delete(ctx context.Context, userID uuid.UUID) error
}

type Service struct {
	users     UserStore
	issuer    *Issuer
	dummyHash string
}

func NewService(users UserStore, issuer *Issuer) (*Service, error) {
	dummy, err := argon2id.CreateHash("dummy", argon2id.DefaultParams)
	if err != nil {
		return nil, err
	}
	return &Service{users: users, issuer: issuer, dummyHash: dummy}, nil
}
