-- +goose Up
ALTER TABLE nodes
    ADD COLUMN update_state text NOT NULL DEFAULT '',
    ADD COLUMN update_reason text NOT NULL DEFAULT '',
    ADD COLUMN updates_held boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE nodes
    DROP COLUMN update_state,
    DROP COLUMN update_reason,
    DROP COLUMN updates_held;
