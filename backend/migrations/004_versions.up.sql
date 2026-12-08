CREATE TABLE versions (
    id           uuid PRIMARY KEY,
    tag          text NOT NULL,
    platform     text NOT NULL CHECK (platform IN ('linux', 'windows', 'macos', 'android', 'ios')),
    filename     text NOT NULL,
    changelog    text NOT NULL,
    storage_path text NOT NULL,
    uploaded_by  uuid NOT NULL REFERENCES users (id),
    package_id   uuid NOT NULL REFERENCES packages (id),
    status       text NOT NULL CHECK (status IN ('uploading', 'waiting', 'expired', 'approved', 'refused')),
    UNIQUE (package_id, platform, tag)
);
