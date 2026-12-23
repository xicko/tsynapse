-- +goose Up
ALTER TABLE settings
    ADD COLUMN agent_answer_minutes integer NOT NULL DEFAULT 480 CHECK (agent_answer_minutes BETWEEN 10 AND 1440);

-- +goose Down
ALTER TABLE settings DROP COLUMN agent_answer_minutes;
