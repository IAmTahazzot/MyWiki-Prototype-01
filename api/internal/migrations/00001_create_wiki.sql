-- +goose Up
CREATE TABLE categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 100),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX categories_name_lower_unique ON categories (lower(name));

CREATE TABLE entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id uuid REFERENCES categories (id) ON DELETE SET NULL,
    title text CHECK (title IS NULL OR length(title) <= 200),
    body text NOT NULL,
    tags text[] NOT NULL DEFAULT '{}',
    search_vector tsvector GENERATED ALWAYS AS (
        to_tsvector('simple', coalesce(title, '') || ' ' || body)
    ) STORED,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX entries_category_updated_idx ON entries (category_id, updated_at DESC);
CREATE INDEX entries_tags_idx ON entries USING gin (tags);
CREATE INDEX entries_search_idx ON entries USING gin (search_vector);

-- +goose Down
DROP TABLE entries;
DROP TABLE categories;
