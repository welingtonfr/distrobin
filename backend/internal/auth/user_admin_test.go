package auth

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"uuid"

	"github.com/alexedwards/argon2id"
)

func TestSetRoleRules(t *testing.T) {
	super := User{ID: uuid.NewV7(), Email: "s@x.com", Role: Superadmin}
	admin := User{ID: uuid.NewV7(), Email: "a@x.com", Role: Admin}
	guest := User{ID: uuid.NewV7(), Email: "g@x.com", Role: Guest}

	cases := []struct {
		name   string
		actor  User
		target uuid.UUID
		role   Role
		want   error
	}{
		{"admin promotes guest", admin, guest.ID, Admin, nil},
		{"superadmin promotes to superadmin", super, guest.ID, Superadmin, nil},
		{"admin cannot grant superadmin", admin, guest.ID, Superadmin, ErrRoleDenied},
		{"admin cannot demote superadmin", admin, super.ID, Guest, ErrRoleDenied},
		{"nobody changes own role", super, super.ID, Guest, ErrOwnRole},
		{"unknown role", super, guest.ID, "root", ErrInvalidRole},
		{"unknown user", super, uuid.NewV7(), Guest, ErrUserNotFound},
	}
	for _, c := range cases {
		store := memoryStore{super.Email: super, admin.Email: admin, guest.Email: guest}
		service := &Service{users: store}
		if err := service.SetRole(context.Background(), c.actor, c.target, c.role); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
		if changed, err := store.FindByID(context.Background(), c.target); err == nil && c.want == nil && changed.Role != c.role {
			t.Errorf("%s: role is %s", c.name, changed.Role)
		}
	}
}

func TestListUsersPaginates(t *testing.T) {
	store := memoryStore{}
	for i := range UsersPageSize + 1 {
		email := fmt.Sprintf("u%02d@x.com", i)
		store[email] = User{ID: uuid.NewV7(), Email: email}
	}
	service := &Service{users: store}
	for page, want := range map[int]int{0: UsersPageSize, 1: UsersPageSize, 2: 1, 3: 0} {
		got, err := service.ListUsers(context.Background(), page)
		if err != nil || len(got.Items) != want || got.Total != UsersPageSize+1 {
			t.Errorf("page %d: %d items, total %d, %v", page, len(got.Items), got.Total, err)
		}
	}
}

func TestDeleteUserRules(t *testing.T) {
	super := User{ID: uuid.NewV7(), Email: "s@x.com", Role: Superadmin}
	admin := User{ID: uuid.NewV7(), Email: "a@x.com", Role: Admin}
	guest := User{ID: uuid.NewV7(), Email: "g@x.com", Role: Guest}
	other := User{ID: uuid.NewV7(), Email: "o@x.com", Role: Superadmin}

	cases := []struct {
		name   string
		actor  User
		target uuid.UUID
		want   error
	}{
		{"superadmin deletes guest", super, guest.ID, nil},
		{"superadmin deletes admin", super, admin.ID, nil},
		{"superadmin deletes another superadmin", super, other.ID, nil},
		{"nobody deletes self", super, super.ID, ErrOwnDelete},
		{"unknown user", super, uuid.NewV7(), ErrUserNotFound},
	}
	for _, c := range cases {
		store := memoryStore{super.Email: super, admin.Email: admin, guest.Email: guest, other.Email: other}
		service := &Service{users: store}
		if err := service.DeleteUser(context.Background(), c.actor, c.target); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
		if _, err := store.FindByID(context.Background(), c.target); c.want == nil && err == nil {
			t.Errorf("%s: user still exists", c.name)
		}
	}
}

func TestChangePassword(t *testing.T) {
	ctx := context.Background()
	hash, err := argon2id.CreateHash("old-password", argon2id.DefaultParams)
	if err != nil {
		t.Fatal(err)
	}
	user := User{ID: uuid.NewV7(), Email: "u@x.com", PasswordHash: hash}
	store := memoryStore{user.Email: user}
	service := &Service{users: store}

	if err := service.ChangePassword(ctx, user, "wrong", "new-password"); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("wrong current password: %v", err)
	}
	if err := service.ChangePassword(ctx, user, "old-password", "short"); !errors.Is(err, ErrInvalidPassword) {
		t.Errorf("short new password: %v", err)
	}
	if store[user.Email].PasswordHash != hash {
		t.Fatal("password changed by a rejected request")
	}
	if err := service.ChangePassword(ctx, user, "old-password", "new-password"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := argon2id.ComparePasswordAndHash("new-password", store[user.Email].PasswordHash); !ok {
		t.Error("new password does not match the stored hash")
	}
}
