package version

import (
	"context"
	"errors"
	"strings"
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

const selectVersion = `SELECT id::text, tag, platform, filename, changelog, storage_path,
	uploaded_by::text, package_id::text, status, created_at, updated_at, COALESCE(token_id::text, ''),
	arch, sha256, size, signature, format, stable FROM versions`

const visible = `package_id = $1 AND deleted_at IS NULL AND (NOT $2 OR status = 'approved')`

func (s *PostgresStore) List(ctx context.Context, packageID uuid.UUID, onlyApproved bool, before string, limit int) ([]Version, error) {
	// ids são UUIDv7, então ordenar por id é ordenar por data
	rows, err := s.pool.Query(ctx,
		selectVersion+` WHERE `+visible+` AND tag IN (
			SELECT tag FROM versions WHERE `+visible+` GROUP BY tag
			HAVING $3 = '' OR min(id::text) < $3
			ORDER BY min(id::text) DESC LIMIT $4)
		ORDER BY min(id::text) OVER (PARTITION BY tag) DESC, id DESC`,
		packageID.String(), onlyApproved, before, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (s *PostgresStore) Find(ctx context.Context, versionID uuid.UUID) (Version, error) {
	rows, err := s.pool.Query(ctx, selectVersion+` WHERE id = $1 AND deleted_at IS NULL`, versionID.String())
	if err != nil {
		return Version{}, err
	}
	v, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return Version{}, ErrNotFound
	}
	return v, err
}

func (s *PostgresStore) Create(ctx context.Context, v Version) error {
	tag, err := s.pool.Exec(ctx, `WITH p AS (SELECT id FROM packages WHERE id = $8 AND deleted_at IS NULL FOR SHARE)
		INSERT INTO versions (id, tag, platform, filename, changelog, storage_path, uploaded_by, package_id, status, token_id, arch, format)
		SELECT $1::uuid, $2, $3, $4, $5, $6, $7::uuid, id, $9, NULLIF($10, '')::uuid, $11, $12 FROM p`,
		v.ID.String(), v.Tag, string(v.Platform), v.Filename, v.Changelog, v.StoragePath,
		v.UploadedBy.String(), v.PackageID.String(), string(v.Status), v.KeyID, string(v.Arch), v.Format)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrInvalidPackage
	}
	return translate(err)
}

func (s *PostgresStore) Update(ctx context.Context, v Version) error {
	tag, err := s.pool.Exec(ctx, `UPDATE versions SET tag = $2, changelog = $3, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`,
		v.ID.String(), v.Tag, v.Changelog)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return translate(err)
}

func (s *PostgresStore) UpdateStatus(ctx context.Context, versionID uuid.UUID, from, to Status) error {
	tag, err := s.pool.Exec(ctx, `UPDATE versions SET status = $3, stable = false, updated_at = now() WHERE id = $1 AND status = $2 AND deleted_at IS NULL`,
		versionID.String(), string(from), string(to))
	if err == nil && tag.RowsAffected() == 0 {
		return ErrInvalidTransition
	}
	return err
}

func (s *PostgresStore) Highlights(ctx context.Context, packageID uuid.UUID) ([]Version, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT DISTINCT ON (platform, arch, format)`+strings.TrimPrefix(selectVersion, "SELECT")+
			` WHERE package_id = $1 AND status = 'approved' AND deleted_at IS NULL
		ORDER BY platform, arch, format, stable DESC, id DESC`,
		packageID.String())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (s *PostgresStore) SetStable(ctx context.Context, v Version, stable bool) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if stable {
			_, err := tx.Exec(ctx, `UPDATE versions SET stable = false, updated_at = now()
				WHERE package_id = $1 AND platform = $2 AND arch = $3 AND format = $4 AND id <> $5 AND stable AND deleted_at IS NULL`,
				v.PackageID.String(), string(v.Platform), string(v.Arch), v.Format, v.ID.String())
			if err != nil {
				return err
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE versions SET stable = $2, updated_at = now()
			WHERE id = $1 AND (NOT $2 OR status = 'approved') AND deleted_at IS NULL`, v.ID.String(), stable)
		if err == nil && tag.RowsAffected() == 0 {
			return ErrNotApproved
		}
		return err
	})
}

func (s *PostgresStore) MarkUploaded(ctx context.Context, v Version) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE versions SET status = 'waiting', storage_path = $2, sha256 = $3, size = $4, signature = $5, updated_at = now()
		WHERE id = $1 AND status = 'uploading' AND deleted_at IS NULL`,
		v.ID.String(), v.StoragePath, v.SHA256, v.Size, v.Signature)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrInvalidTransition
	}
	return err
}

func (s *PostgresStore) Delete(ctx context.Context, versionID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `UPDATE versions SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, versionID.String())
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (s *PostgresStore) UpdatePolicy(ctx context.Context, packageID uuid.UUID) (release.Policy, error) {
	var policy release.Policy
	err := s.pool.QueryRow(ctx,
		`SELECT updates_enabled, public_key, identifier FROM packages WHERE id = $1 AND deleted_at IS NULL`, packageID.String()).
		Scan(&policy.Enabled, &policy.PublicKey, &policy.Identifier)
	if errors.Is(err, pgx.ErrNoRows) {
		return policy, ErrInvalidPackage
	}
	return policy, err
}

func (s *PostgresStore) FindByTag(ctx context.Context, packageID uuid.UUID, p platform.Platform, a platform.Arch, format, tag string) (Version, error) {
	rows, err := s.pool.Query(ctx,
		selectVersion+` WHERE package_id = $1 AND platform = $2 AND arch = $3 AND format = $4 AND tag = $5 AND deleted_at IS NULL`,
		packageID.String(), string(p), string(a), format, strings.TrimSpace(tag))
	if err != nil {
		return Version{}, err
	}
	v, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return Version{}, ErrNotFound
	}
	return v, err
}

func (s *PostgresStore) Resume(ctx context.Context, v Version) error {
	tag, err := s.pool.Exec(ctx, `UPDATE versions SET storage_path = $2, filename = $3, changelog = $4,
		token_id = $5::uuid, uploaded_by = $6::uuid, updated_at = now()
		WHERE id = $1 AND status = 'uploading' AND deleted_at IS NULL`,
		v.ID.String(), v.StoragePath, v.Filename, v.Changelog, v.KeyID, v.UploadedBy.String())
	if err == nil && tag.RowsAffected() == 0 {
		return ErrInvalidTransition
	}
	return err
}

func scan(row pgx.CollectableRow) (Version, error) {
	var v Version
	var versionID, uploadedBy, packageID string
	err := row.Scan(&versionID, &v.Tag, &v.Platform, &v.Filename, &v.Changelog, &v.StoragePath,
		&uploadedBy, &packageID, &v.Status, &v.CreatedAt, &v.UpdatedAt, &v.KeyID,
		&v.Arch, &v.SHA256, &v.Size, &v.Signature, &v.Format, &v.Stable)
	if err != nil {
		return v, err
	}
	if v.ID, err = uuid.Parse(versionID); err != nil {
		return v, err
	}
	if v.UploadedBy, err = uuid.Parse(uploadedBy); err != nil {
		return v, err
	}
	v.PackageID, err = uuid.Parse(packageID)
	return v, err
}

func translate(err error) error {
	switch {
	case db.Is(err, db.UniqueViolation):
		return ErrTagTaken
	case db.Is(err, db.ForeignKeyViolation):
		return ErrInvalidPackage
	}
	return err
}
