-- +goose Up
CREATE TABLE settings (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    alerts_enabled boolean NOT NULL DEFAULT true,
    wake_enabled boolean NOT NULL DEFAULT true,
    updated_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO settings DEFAULT VALUES;

-- +goose Down
DROP TABLE settings;
