ALTER TABLE versions ADD COLUMN stable boolean NOT NULL DEFAULT false;

CREATE UNIQUE INDEX versions_stable_key ON versions (package_id, platform, arch, format) WHERE stable AND status = 'approved' AND deleted_at IS NULL;
