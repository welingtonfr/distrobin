CREATE TABLE packages (
    id          uuid PRIMARY KEY,
    name        text NOT NULL UNIQUE,
    category_id uuid NOT NULL REFERENCES categories (id)
);
