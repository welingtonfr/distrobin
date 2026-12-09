ALTER TABLE packages
    ADD COLUMN updates_enabled boolean NOT NULL DEFAULT false,
    ADD COLUMN public_key text NOT NULL DEFAULT '';

ALTER TABLE versions
    ADD COLUMN arch text NOT NULL DEFAULT 'universal' CHECK (arch IN ('x64', 'arm64', 'universal')),
    ADD COLUMN sha256 text NOT NULL DEFAULT '',
    ADD COLUMN size bigint NOT NULL DEFAULT 0,
    ADD COLUMN signature text NOT NULL DEFAULT '';

DROP INDEX versions_package_id_platform_tag_key;
CREATE UNIQUE INDEX versions_package_id_platform_tag_key ON versions (package_id, platform, arch, tag) WHERE deleted_at IS NULL;
