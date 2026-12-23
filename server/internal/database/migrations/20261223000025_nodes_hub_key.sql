-- +goose Up
ALTER TABLE hub_identity ADD COLUMN signing_seed bytea;

-- +goose Down
ALTER TABLE hub_identity DROP COLUMN signing_seed;
