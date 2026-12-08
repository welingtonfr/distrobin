package category

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/core/db"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (p *PostgresStore) List(ctx context.Context) ([]Category, error) {
	rows, err := p.pool.Query(ctx, `SELECT id::text, name, created_at, updated_at, sort_order FROM categories WHERE deleted_at IS NULL ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (p *PostgresStore) Find(ctx context.Context, categoryID uuid.UUID) (Category, error) {
	rows, err := p.pool.Query(ctx, `SELECT id::text, name, created_at, updated_at, sort_order FROM categories WHERE id = $1 AND deleted_at IS NULL`, categoryID.String())
	if err != nil {
		return Category{}, err
	}
	c, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return c, err
}

func (p *PostgresStore) Create(ctx context.Context, c Category) error {
	_, err := p.pool.Exec(ctx, `INSERT INTO categories (id, name, sort_order) VALUES ($1, $2, $3)`, c.ID.String(), c.Name, c.Order)
	return translate(err)
}

func (p *PostgresStore) Update(ctx context.Context, c Category) error {
	tag, err := p.pool.Exec(ctx, `UPDATE categories SET name = $2, sort_order = $3, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, c.ID.String(), c.Name, c.Order)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return translate(err)
}

func (p *PostgresStore) Delete(ctx context.Context, categoryID uuid.UUID) error {
	err := db.SoftDeleteParent(ctx, p.pool, "categories", "packages", "category_id", categoryID.String())
	switch {
	case errors.Is(err, db.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, db.ErrInUse):
		return ErrInUse
	}
	return err
}

func scan(row pgx.CollectableRow) (Category, error) {
	var c Category
	var categoryID string
	if err := row.Scan(&categoryID, &c.Name, &c.CreatedAt, &c.UpdatedAt, &c.Order); err != nil {
		return c, err
	}
	var err error
	c.ID, err = uuid.Parse(categoryID)
	return c, err
}

func translate(err error) error {
	if db.Is(err, db.UniqueViolation) {
		return ErrNameTaken
	}
	return err
}
