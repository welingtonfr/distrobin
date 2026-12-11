package auth

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/core/db"
)

type PostgresUsers struct {
	pool *pgxpool.Pool
}

func NewPostgresUsers(pool *pgxpool.Pool) *PostgresUsers {
	return &PostgresUsers{pool: pool}
}

func (p *PostgresUsers) Create(ctx context.Context, u User) error {
	_, err := p.pool.Exec(ctx,
		`INSERT INTO users (id, name, email, password_hash, role) VALUES ($1, $2, $3, $4, $5)`,
		u.ID.String(), u.Name, u.Email, u.PasswordHash, string(u.Role))
	if db.Is(err, db.UniqueViolation) {
		return ErrEmailTaken
	}
	return err
}

func (p *PostgresUsers) FindByEmail(ctx context.Context, email string) (User, error) {
	return p.findOne(ctx, `email = $1`, email)
}

func (p *PostgresUsers) FindByID(ctx context.Context, userID uuid.UUID) (User, error) {
	return p.findOne(ctx, `id = $1`, userID.String())
}

func (p *PostgresUsers) List(ctx context.Context, limit, offset int) ([]User, int, error) {
	var total int
	if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE deleted_at IS NULL`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := p.pool.Query(ctx,
		`SELECT id::text, name, email, role FROM users WHERE deleted_at IS NULL
		ORDER BY lower(name), id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	users, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (User, error) {
		var u User
		var userID string
		if err := row.Scan(&userID, &u.Name, &u.Email, &u.Role); err != nil {
			return User{}, err
		}
		var err error
		u.ID, err = uuid.Parse(userID)
		return u, err
	})
	return users, total, err
}

func (p *PostgresUsers) UpdateRole(ctx context.Context, userID uuid.UUID, role Role) error {
	tag, err := p.pool.Exec(ctx,
		`UPDATE users SET role = $2, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`,
		userID.String(), string(role))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (p *PostgresUsers) UpdatePassword(ctx context.Context, userID uuid.UUID, hash string) error {
	return p.touch(ctx, `UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, userID, hash)
}

func (p *PostgresUsers) Delete(ctx context.Context, userID uuid.UUID) error {
	return p.touch(ctx, `UPDATE users SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, userID)
}

func (p *PostgresUsers) touch(ctx context.Context, query string, userID uuid.UUID, args ...any) error {
	tag, err := p.pool.Exec(ctx, query, append([]any{userID.String()}, args...)...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// where é sempre uma constante deste arquivo; o valor vai como parâmetro.
func (p *PostgresUsers) findOne(ctx context.Context, where, value string) (User, error) {
	var u User
	var userID string
	err := p.pool.QueryRow(ctx,
		`SELECT id::text, name, email, password_hash, role FROM users WHERE deleted_at IS NULL AND `+where, value).
		Scan(&userID, &u.Name, &u.Email, &u.PasswordHash, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, err
	}
	u.ID, err = uuid.Parse(userID)
	return u, err
}
