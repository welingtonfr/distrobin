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
		u.ID, u.Name, u.Email, u.PasswordHash, string(u.Role))
	if db.Is(err, db.UniqueViolation) {
		return ErrEmailTaken
	}
	return err
}

func (p *PostgresUsers) FindByEmail(ctx context.Context, email string) (User, error) {
	return p.findOne(ctx, `email = $1`, email)
}

func (p *PostgresUsers) FindByID(ctx context.Context, userID uuid.UUID) (User, error) {
	return p.findOne(ctx, `id = $1`, userID)
}

func (p *PostgresUsers) List(ctx context.Context, limit, offset int) ([]User, int, error) {
	var total int
	if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE deleted_at IS NULL`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := p.pool.Query(ctx,
		`SELECT id, name, email, role FROM users WHERE deleted_at IS NULL
		ORDER BY lower(name), id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	users, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (User, error) {
		var u User
		err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role)
		return u, err
	})
	return users, total, err
}

func (p *PostgresUsers) UpdateRole(ctx context.Context, userID uuid.UUID, role Role) error {
	tag, err := p.pool.Exec(ctx,
		`UPDATE users SET role = $2, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`,
		userID, string(role))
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
	tag, err := p.pool.Exec(ctx, query, append([]any{userID}, args...)...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// where é sempre uma constante deste arquivo; o valor vai como parâmetro.
func (p *PostgresUsers) findOne(ctx context.Context, where string, value any) (User, error) {
	var u User
	err := p.pool.QueryRow(ctx,
		`SELECT id, name, email, password_hash, role FROM users WHERE deleted_at IS NULL AND `+where, value).
		Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	return u, err
}
