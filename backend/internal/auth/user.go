package auth

import (
	"net/mail"
	"strings"
	"uuid"

	"github.com/welingtonfr/distrobin/internal/core/id"
)

const (
	minPassword = 8
	maxPassword = 128
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"`
}

func newUser(name, email, password string, role Role) (User, error) {
	name, email = strings.TrimSpace(name), normalizeEmail(email)
	address, err := mail.ParseAddress(email)
	if name == "" || err != nil || address.Address != email || !validPassword(password) {
		return User{}, ErrInvalidInput
	}
	return User{ID: id.New(), Name: name, Email: email, Role: role}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validPassword(password string) bool {
	return len(password) >= minPassword && len(password) <= maxPassword
}

func (u User) CanSetRole(target User, role Role) error {
	switch {
	case !role.Valid():
		return ErrInvalidRole
	case u.ID == target.ID:
		return ErrOwnRole
	case !u.Role.CanManage(role) || !u.Role.CanManage(target.Role):
		return ErrRoleDenied
	}
	return nil
}

func (u User) CanDelete(target User) error {
	if u.ID == target.ID {
		return ErrOwnDelete
	}
	return nil
}
