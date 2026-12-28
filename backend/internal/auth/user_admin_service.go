package auth

import (
	"context"
	"net/http"
	"uuid"

	"github.com/alexedwards/argon2id"

	"github.com/welingtonfr/distrobin/internal/core/failure"
)

const (
	UsersPageSize = 20
	maxPage       = 1_000_000
)

var (
	ErrInvalidRole = failure.New("invalid_role", "invalid role", http.StatusBadRequest)
	ErrOwnRole     = failure.New("own_role", "you cannot change your own role", http.StatusForbidden)
	ErrRoleDenied  = failure.New("role_denied", "only a superadmin can manage superadmins", http.StatusForbidden)
	ErrOwnDelete   = failure.New("own_delete", "you cannot delete your own account", http.StatusForbidden)

	ErrInvalidPassword = failure.New("invalid_password", "the new password must have 8 to 128 characters", http.StatusBadRequest)
	ErrWrongPassword   = failure.New("wrong_password", "the current password is incorrect", http.StatusBadRequest)
)

type UserPage struct {
	Items    []User `json:"items"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

func (s *Service) ListUsers(ctx context.Context, page int) (UserPage, error) {
	page = min(max(page, 1), maxPage)
	users, total, err := s.users.List(ctx, UsersPageSize, (page-1)*UsersPageSize)
	if err != nil {
		return UserPage{}, err
	}
	return UserPage{Items: users, Total: total, Page: page, PageSize: UsersPageSize}, nil
}

func (s *Service) SetRole(ctx context.Context, actor User, userID uuid.UUID, role Role) error {
	target, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := actor.CanSetRole(target, role); err != nil {
		return err
	}
	return s.users.UpdateRole(ctx, userID, role)
}

func (s *Service) DeleteUser(ctx context.Context, actor User, userID uuid.UUID) error {
	target, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := actor.CanDelete(target); err != nil {
		return err
	}
	return s.users.Delete(ctx, userID)
}

func (s *Service) ChangePassword(ctx context.Context, actor User, current, next string) error {
	if !validPassword(next) {
		return ErrInvalidPassword
	}
	if len(current) > maxPassword {
		return ErrWrongPassword
	}
	ok, err := argon2id.ComparePasswordAndHash(current, actor.PasswordHash)
	if err != nil {
		return err
	}
	if !ok {
		return ErrWrongPassword
	}
	hash, err := argon2id.CreateHash(next, argon2id.DefaultParams)
	if err != nil {
		return err
	}
	return s.users.UpdatePassword(ctx, actor.ID, hash)
}
