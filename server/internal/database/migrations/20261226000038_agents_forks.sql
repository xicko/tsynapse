-- +goose Up
ALTER TABLE agent_events
    ADD COLUMN conversation text NOT NULL DEFAULT '',
    ADD COLUMN place text NOT NULL DEFAULT '';

ALTER TABLE agent_sessions
    ADD COLUMN forked_from uuid,
    ADD COLUMN forked_at bigint NOT NULL DEFAULT 0;

CREATE INDEX agent_sessions_forked_from_idx ON agent_sessions (forked_from) WHERE forked_from IS NOT NULL;

-- +goose Down
DROP INDEX agent_sessions_forked_from_idx;

ALTER TABLE agent_sessions
    DROP COLUMN forked_at,
    DROP COLUMN forked_from;

ALTER TABLE agent_events
    DROP COLUMN place,
    DROP COLUMN conversation;
