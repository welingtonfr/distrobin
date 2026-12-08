CREATE TABLE publish_tokens (
    id           uuid PRIMARY KEY,
    name         text NOT NULL,
    token_hash   text NOT NULL UNIQUE,
    package_id   uuid NOT NULL REFERENCES packages (id),
    created_by   uuid NOT NULL REFERENCES users (id),
    auto_approve boolean NOT NULL DEFAULT false,
    expires_at   timestamptz NOT NULL,
    last_used_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    deleted_at   timestamptz
);
ALTER TABLE versions ADD COLUMN token_id uuid REFERENCES publish_tokens (id);
