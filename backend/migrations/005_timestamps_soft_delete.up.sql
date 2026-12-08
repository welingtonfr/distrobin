ALTER TABLE users
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN deleted_at timestamptz;
ALTER TABLE categories
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN deleted_at timestamptz;
ALTER TABLE packages
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN deleted_at timestamptz;
ALTER TABLE versions
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN deleted_at timestamptz;

-- a unicidade passa a valer só entre os registros não apagados
ALTER TABLE users DROP CONSTRAINT users_email_key;
CREATE UNIQUE INDEX users_email_key ON users (email) WHERE deleted_at IS NULL;
ALTER TABLE categories DROP CONSTRAINT categories_name_key;
CREATE UNIQUE INDEX categories_name_key ON categories (name) WHERE deleted_at IS NULL;
ALTER TABLE packages DROP CONSTRAINT packages_name_key;
CREATE UNIQUE INDEX packages_name_key ON packages (name) WHERE deleted_at IS NULL;
ALTER TABLE versions DROP CONSTRAINT versions_package_id_platform_tag_key;
CREATE UNIQUE INDEX versions_package_id_platform_tag_key ON versions (package_id, platform, tag) WHERE deleted_at IS NULL;
