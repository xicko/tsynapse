-- +goose Up
CREATE TABLE agent_session_allowances (
    session_id uuid PRIMARY KEY REFERENCES agent_sessions (id) ON DELETE CASCADE,
    tokens bigint CHECK (tokens > 0),
    minutes bigint CHECK (minutes > 0),
    tokens_before bigint NOT NULL,
    worked_seconds bigint NOT NULL DEFAULT 0,
    CHECK (tokens IS NOT NULL OR minutes IS NOT NULL)
);

ALTER TABLE agent_crew_notes DROP CONSTRAINT agent_crew_notes_kind_check;
ALTER TABLE agent_crew_notes ADD CONSTRAINT agent_crew_notes_kind_check
    CHECK (kind IN ('finished', 'unanswered', 'paused', 'stopped', 'failed', 'limit', 'message', 'sent', 'ended', 'allowance', 'queued', 'undelivered'));

-- +goose Down
UPDATE agent_crew_notes SET kind = 'stopped' WHERE kind = 'allowance';
ALTER TABLE agent_crew_notes DROP CONSTRAINT agent_crew_notes_kind_check;
ALTER TABLE agent_crew_notes ADD CONSTRAINT agent_crew_notes_kind_check
    CHECK (kind IN ('finished', 'unanswered', 'paused', 'stopped', 'failed', 'limit', 'message', 'sent', 'ended'));

DROP TABLE agent_session_allowances;
