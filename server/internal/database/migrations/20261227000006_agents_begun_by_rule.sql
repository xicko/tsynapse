-- +goose Up
ALTER TABLE agent_sessions
    DROP CONSTRAINT agent_sessions_begun_by_check,
    ADD CONSTRAINT agent_sessions_begun_by_check CHECK (begun_by IN ('', 'schedule', 'hand_over', 'manager', 'opinion', 'rule'));

-- +goose Down
UPDATE agent_sessions SET begun_by = 'schedule' WHERE begun_by = 'rule';

ALTER TABLE agent_sessions
    DROP CONSTRAINT agent_sessions_begun_by_check,
    ADD CONSTRAINT agent_sessions_begun_by_check CHECK (begun_by IN ('', 'schedule', 'hand_over', 'manager', 'opinion'));
