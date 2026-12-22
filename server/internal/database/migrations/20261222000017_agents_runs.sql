-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN run bigint NOT NULL DEFAULT 1,
    ADD COLUMN node_instance text NOT NULL DEFAULT '',
    ADD COLUMN node_event bigint NOT NULL DEFAULT 0,
    ADD COLUMN last_sequence bigint NOT NULL DEFAULT 0;

CREATE INDEX agent_sessions_running_idx ON agent_sessions (node_id)
    WHERE state IN ('starting', 'working', 'waiting', 'idle');

CREATE INDEX agent_approvals_session_idx ON agent_approvals (session_id);

-- +goose Down
DROP INDEX agent_approvals_session_idx;
DROP INDEX agent_sessions_running_idx;

ALTER TABLE agent_sessions
    DROP COLUMN last_sequence,
    DROP COLUMN node_event,
    DROP COLUMN node_instance,
    DROP COLUMN run;
