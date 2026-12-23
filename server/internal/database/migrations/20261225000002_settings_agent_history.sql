-- +goose Up
ALTER TABLE settings
    ADD COLUMN agent_history_days integer NOT NULL DEFAULT 90 CHECK (agent_history_days BETWEEN 0 AND 3650);

-- +goose Down
ALTER TABLE settings DROP COLUMN agent_history_days;
