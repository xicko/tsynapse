-- +goose Up
ALTER TABLE agent_sessions
    DROP CONSTRAINT agent_sessions_begun_by_check,
    ADD CONSTRAINT agent_sessions_begun_by_check CHECK (begun_by IN ('', 'schedule', 'hand_over', 'manager'));

CREATE TABLE agent_crew_notes (
    id uuid PRIMARY KEY,
    worker_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('finished', 'unanswered', 'paused', 'stopped', 'failed', 'limit', 'message', 'sent', 'ended')),
    body text NOT NULL DEFAULT '',
    at timestamptz NOT NULL,
    told_at timestamptz
);

CREATE INDEX agent_crew_notes_worker_idx ON agent_crew_notes (worker_id, at);
CREATE INDEX agent_crew_notes_untold_idx ON agent_crew_notes (worker_id) WHERE told_at IS NULL;

-- +goose Down
DROP TABLE agent_crew_notes;

UPDATE agent_sessions SET begun_by = '' WHERE begun_by = 'manager';

ALTER TABLE agent_sessions
    DROP CONSTRAINT agent_sessions_begun_by_check,
    ADD CONSTRAINT agent_sessions_begun_by_check CHECK (begun_by IN ('', 'schedule', 'hand_over'));
