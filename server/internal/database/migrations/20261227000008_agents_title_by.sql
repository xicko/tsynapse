-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN title_by text NOT NULL DEFAULT 'person' CHECK (title_by IN ('', 'person', 'manager', 'worker'));

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN title_by;
