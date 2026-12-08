-- uma única linha; vazio significa "usar o padrão do front"
CREATE TABLE settings (
    id         boolean PRIMARY KEY DEFAULT true CHECK (id),
    name       text NOT NULL DEFAULT '',
    color      text NOT NULL DEFAULT '',
    logo_path  text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO settings DEFAULT VALUES;
