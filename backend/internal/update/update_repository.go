package update

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/core/db"
	"github.com/welingtonfr/distrobin/internal/core/release"
	"github.com/welingtonfr/distrobin/internal/platform"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) Find(ctx context.Context, identifier string) (uuid.UUID, release.Policy, error) {
	var packageID string
	var policy release.Policy
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, updates_enabled, public_key, identifier FROM packages
		WHERE identifier = $1 AND identifier <> '' AND deleted_at IS NULL`, identifier).
		Scan(&packageID, &policy.Enabled, &policy.PublicKey, &policy.Identifier)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.UUID{}, policy, ErrUnavailable
	}
	if err != nil {
		return uuid.UUID{}, policy, err
	}
	parsed, err := uuid.Parse(packageID)
	return parsed, policy, err
}

func (s *PostgresStore) SavePolicy(ctx context.Context, packageID uuid.UUID, policy release.Policy) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE packages SET updates_enabled = $2, public_key = $3, identifier = $4, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`,
		packageID.String(), policy.Enabled, policy.PublicKey, policy.Identifier)
	if db.Is(err, db.UniqueViolation) {
		return ErrIdentifierTaken
	}
	if err == nil && tag.RowsAffected() == 0 {
		return ErrUnavailable
	}
	return err
}

func (s *PostgresStore) Approved(ctx context.Context, packageID uuid.UUID, p platform.Platform) ([]Release, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT tag, arch, changelog, filename, storage_path, sha256, signature, size, format, stable FROM versions
		WHERE package_id = $1 AND platform = $2 AND status = 'approved' AND deleted_at IS NULL ORDER BY id DESC`,
		packageID.String(), string(p))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Release])
}
