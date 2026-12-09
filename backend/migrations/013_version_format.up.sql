ALTER TABLE versions ADD COLUMN format text NOT NULL DEFAULT '';

DROP INDEX versions_package_id_platform_tag_key;
CREATE UNIQUE INDEX versions_package_id_platform_tag_key ON versions (package_id, platform, arch, format, tag) WHERE deleted_at IS NULL;
