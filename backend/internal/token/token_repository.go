package token

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

const columns = `id::text, name, package_id::text, created_by::text, auto_approve, expires_at, last_used_at`

func (p *PostgresStore) List(ctx context.Context, packageID uuid.UUID) ([]Token, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT `+columns+` FROM publish_tokens WHERE package_id = $1 AND deleted_at IS NULL ORDER BY id DESC`,
		packageID.String())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (p *PostgresStore) Create(ctx context.Context, t Token, hash string) error {
	tag, err := p.pool.Exec(ctx, `WITH p AS (SELECT id FROM packages WHERE id = $4 AND deleted_at IS NULL FOR SHARE)
		INSERT INTO publish_tokens (id, name, token_hash, package_id, created_by, auto_approve, expires_at)
		SELECT $1::uuid, $2, $3, id, $5::uuid, $6, $7 FROM p`,
		t.ID.String(), t.Name, hash, t.PackageID.String(), t.CreatedBy.String(), t.AutoApprove, t.ExpiresAt)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrInvalidPackage
	}
	return err
}

func (p *PostgresStore) Revoke(ctx context.Context, tokenID uuid.UUID) error {
	tag, err := p.pool.Exec(ctx,
		`UPDATE publish_tokens SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`,
		tokenID.String())
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (p *PostgresStore) Use(ctx context.Context, hash string) (Token, error) {
	rows, err := p.pool.Query(ctx, `UPDATE publish_tokens SET last_used_at = now()
		WHERE token_hash = $1 AND deleted_at IS NULL AND expires_at > now()
		AND EXISTS (SELECT 1 FROM packages p WHERE p.id = package_id AND p.deleted_at IS NULL)
		AND EXISTS (SELECT 1 FROM users u WHERE u.id = created_by AND u.deleted_at IS NULL
			AND u.role IN ('admin', 'superadmin'))
		RETURNING `+columns, hash)
	if err != nil {
		return Token{}, err
	}
	t, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return Token{}, ErrUnauthorized
	}
	return t, err
}

func scan(row pgx.CollectableRow) (Token, error) {
	var t Token
	var tokenID, packageID, createdBy string
	err := row.Scan(&tokenID, &t.Name, &packageID, &createdBy, &t.AutoApprove, &t.ExpiresAt, &t.LastUsedAt)
	if err != nil {
		return t, err
	}
	if t.ID, err = uuid.Parse(tokenID); err != nil {
		return t, err
	}
	if t.PackageID, err = uuid.Parse(packageID); err != nil {
		return t, err
	}
	t.CreatedBy, err = uuid.Parse(createdBy)
	return t, err
}
