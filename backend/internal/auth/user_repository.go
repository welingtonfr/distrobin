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
