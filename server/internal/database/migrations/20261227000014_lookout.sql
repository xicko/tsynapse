-- +goose Up
CREATE TABLE lookout (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    enabled boolean NOT NULL DEFAULT false,
    chosen_id text,
    entrusted_id text,
    CHECK (enabled OR entrusted_id IS NULL)
);

INSERT INTO lookout DEFAULT VALUES;

-- +goose Down
DROP TABLE lookout;
