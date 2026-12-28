-- +goose Up
ALTER TABLE agent_events ADD COLUMN left_out bigint;
ALTER TABLE agent_sessions ADD COLUMN shortened_through bigint NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN shortened_through;
ALTER TABLE agent_events DROP COLUMN left_out;
