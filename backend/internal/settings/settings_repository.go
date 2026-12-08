package settings

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (p *PostgresStore) Get(ctx context.Context) (Settings, error) {
	var s Settings
	err := p.pool.QueryRow(ctx, `SELECT name, color, logo_path, updated_at FROM settings`).
		Scan(&s.Name, &s.Color, &s.LogoPath, &s.UpdatedAt)
	s.HasLogo = s.LogoPath != ""
	return s, err
}

func (p *PostgresStore) Save(ctx context.Context, name, color string) error {
	_, err := p.pool.Exec(ctx, `UPDATE settings SET name = $1, color = $2, updated_at = now()`, name, color)
	return err
}

func (p *PostgresStore) SetLogo(ctx context.Context, key string) error {
	_, err := p.pool.Exec(ctx, `UPDATE settings SET logo_path = $1, updated_at = now()`, key)
	return err
}
