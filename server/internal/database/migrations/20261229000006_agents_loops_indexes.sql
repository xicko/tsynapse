-- +goose Up
CREATE INDEX agent_sessions_loops_idx ON agent_sessions (id) WHERE loops IS NOT NULL;
CREATE INDEX agent_sessions_stopped_loops_idx ON agent_sessions (id) WHERE stopped_loops IS NOT NULL;

-- +goose Down
DROP INDEX agent_sessions_stopped_loops_idx;
DROP INDEX agent_sessions_loops_idx;
