ALTER TABLE packages ADD COLUMN identifier text NOT NULL DEFAULT '';

UPDATE packages SET updates_enabled = false WHERE updates_enabled;

CREATE UNIQUE INDEX packages_identifier_key ON packages (identifier) WHERE deleted_at IS NULL AND identifier <> '';
