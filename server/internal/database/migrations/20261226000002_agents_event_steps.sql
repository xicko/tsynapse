-- +goose Up
ALTER TABLE agent_events
    ADD COLUMN call text NOT NULL DEFAULT '',
    ADD COLUMN action text NOT NULL DEFAULT '',
    ADD COLUMN about text NOT NULL DEFAULT '',
    ADD COLUMN changes jsonb;

-- +goose Down
ALTER TABLE agent_events
    DROP COLUMN changes,
    DROP COLUMN about,
    DROP COLUMN action,
    DROP COLUMN call;
