-- +goose Up
ALTER TABLE agent_sessions ADD COLUMN begun_by text NOT NULL DEFAULT '' CHECK (begun_by IN ('', 'schedule', 'hand_over'));

CREATE INDEX agent_sessions_unlaunched_idx ON agent_sessions (id) WHERE state = 'starting' AND begun_by <> '';

ALTER TABLE agent_continuations DROP CONSTRAINT agent_continuations_reason_check;
ALTER TABLE agent_continuations
    ADD CONSTRAINT agent_continuations_reason_check CHECK (reason IN ('restart', 'limit', 'schedule', 'hand_over')),
    ADD COLUMN run_id uuid,
    ADD COLUMN result text NOT NULL DEFAULT '' CHECK (result IN ('', 'waiting', 'working', 'finished', 'unanswered', 'stopped', 'failed', 'limit', 'dropped'));

CREATE UNIQUE INDEX agent_continuations_run_idx ON agent_continuations (run_id) WHERE run_id IS NOT NULL;

-- +goose Down
DROP INDEX agent_continuations_run_idx;

DELETE FROM agent_continuations WHERE reason NOT IN ('restart', 'limit');

ALTER TABLE agent_continuations
    DROP COLUMN result,
    DROP COLUMN run_id,
    DROP CONSTRAINT agent_continuations_reason_check;
ALTER TABLE agent_continuations ADD CONSTRAINT agent_continuations_reason_check CHECK (reason IN ('restart', 'limit'));

DROP INDEX agent_sessions_unlaunched_idx;

ALTER TABLE agent_sessions DROP COLUMN begun_by;
