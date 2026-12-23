-- +goose Up
CREATE TABLE hub_identity (
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton)
);

INSERT INTO hub_identity DEFAULT VALUES;

-- +goose Down
DROP TABLE hub_identity;
