package pkg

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

const selectPackage = `SELECT id::text, name, category_id::text, created_at, updated_at, COALESCE(logo_path, ''), updates_enabled, public_key, identifier, description,
	COALESCE((SELECT tag FROM versions WHERE package_id = packages.id AND deleted_at IS NULL AND status = 'approved' ORDER BY id DESC LIMIT 1), '')
	FROM packages`

// shortcut: lista sem paginação, paginar se passar de algumas centenas
func (s *PostgresStore) List(ctx context.Context) ([]Package, error) {
	rows, err := s.pool.Query(ctx, selectPackage+` WHERE deleted_at IS NULL ORDER BY name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (s *PostgresStore) Find(ctx context.Context, packageID uuid.UUID) (Package, error) {
	rows, err := s.pool.Query(ctx, selectPackage+` WHERE id = $1 AND deleted_at IS NULL`, packageID.String())
	if err != nil {
		return Package{}, err
	}
	p, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return Package{}, ErrNotFound
	}
	return p, err
}

// liveCategory trava a categoria para ela não ser apagada durante a escrita
const liveCategory = `SELECT id FROM categories WHERE id = $3::uuid AND deleted_at IS NULL FOR SHARE`

const categoryAllowed = `($3::uuid IS NULL OR EXISTS (SELECT 1 FROM c))`

func categoryParam(categoryID *uuid.UUID) *string {
	if categoryID == nil {
		return nil
	}
	value := categoryID.String()
	return &value
}

func (s *PostgresStore) Create(ctx context.Context, p Package) error {
	tag, err := s.pool.Exec(ctx, `WITH c AS (`+liveCategory+`)
		INSERT INTO packages (id, name, category_id, description) SELECT $1::uuid, $2, $3::uuid, $4 WHERE `+categoryAllowed,
		p.ID.String(), p.Name, categoryParam(p.CategoryID), p.Description)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrInvalidCategory
	}
	return translate(err)
}

func (s *PostgresStore) Update(ctx context.Context, p Package) error {
	tag, err := s.pool.Exec(ctx, `WITH c AS (`+liveCategory+`)
		UPDATE packages SET name = $2, category_id = $3::uuid, description = $4, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL AND `+categoryAllowed,
		p.ID.String(), p.Name, categoryParam(p.CategoryID), p.Description)
	if err == nil && tag.RowsAffected() == 0 {
		// nada mudou: ou o pacote não existe, ou a categoria não existe
		if _, err := s.Find(ctx, p.ID); err != nil {
			return err
		}
		return ErrInvalidCategory
	}
	return translate(err)
}

func (s *PostgresStore) Delete(ctx context.Context, packageID uuid.UUID) error {
	err := db.SoftDeleteParent(ctx, s.pool, "packages", "versions", "package_id", packageID.String())
	switch {
	case errors.Is(err, db.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, db.ErrInUse):
		return ErrInUse
	}
	return err
}

func (s *PostgresStore) SetLogo(ctx context.Context, packageID uuid.UUID, key string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE packages SET logo_path = $2, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`,
		packageID.String(), key)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func scan(row pgx.CollectableRow) (Package, error) {
	var p Package
	var packageID string
	var categoryID *string
	err := row.Scan(&packageID, &p.Name, &categoryID, &p.CreatedAt, &p.UpdatedAt, &p.LogoPath, &p.UpdatesEnabled, &p.PublicKey, &p.Identifier, &p.Description, &p.LatestTag)
	if err != nil {
		return p, err
	}
	if p.ID, err = uuid.Parse(packageID); err != nil {
		return p, err
	}
	p.HasLogo = p.LogoPath != ""
	if categoryID == nil {
		return p, nil
	}
	parsed, err := uuid.Parse(*categoryID)
	p.CategoryID = &parsed
	return p, err
}

func translate(err error) error {
	switch {
	case db.Is(err, db.UniqueViolation):
		return ErrNameTaken
	case db.Is(err, db.ForeignKeyViolation):
		return ErrInvalidCategory
	}
	return err
}
