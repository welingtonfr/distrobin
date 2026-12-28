package update

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/welingtonfr/distrobin/internal/core/db"
	"github.com/welingtonfr/distrobin/internal/core/release"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) Find(ctx context.Context, identifier string) (uuid.UUID, release.Policy, error) {
	var packageID uuid.UUID
	var policy release.Policy
	err := s.pool.QueryRow(ctx,
		`SELECT id, updates_enabled, public_key, identifier FROM packages
		WHERE identifier = $1 AND identifier <> '' AND deleted_at IS NULL`, identifier).
		Scan(&packageID, &policy.Enabled, &policy.PublicKey, &policy.Identifier)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.UUID{}, policy, ErrUnavailable
	}
	return packageID, policy, err
}

func (s *PostgresStore) Policy(ctx context.Context, packageID uuid.UUID) (release.Policy, error) {
	var policy release.Policy
	err := s.pool.QueryRow(ctx,
		`SELECT updates_enabled, public_key, identifier FROM packages WHERE id = $1 AND deleted_at IS NULL`, packageID).
		Scan(&policy.Enabled, &policy.PublicKey, &policy.Identifier)
	if errors.Is(err, pgx.ErrNoRows) {
		return policy, release.ErrUnknownPackage
	}
	return policy, err
}

func (s *PostgresStore) SavePolicy(ctx context.Context, packageID uuid.UUID, policy release.Policy) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE packages SET updates_enabled = $2, public_key = $3, identifier = $4, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`,
		packageID, policy.Enabled, policy.PublicKey, policy.Identifier)
	if db.Is(err, db.UniqueViolation) {
		return ErrIdentifierTaken
	}
	if err == nil && tag.RowsAffected() == 0 {
		return ErrUnavailable
	}
	return err
}
