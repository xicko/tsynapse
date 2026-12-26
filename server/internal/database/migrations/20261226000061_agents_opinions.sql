-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN opinion_of uuid,
    ADD COLUMN opinion_at bigint NOT NULL DEFAULT 0,
    ADD COLUMN opinion_on uuid,
    DROP CONSTRAINT agent_sessions_begun_by_check,
    ADD CONSTRAINT agent_sessions_begun_by_check CHECK (begun_by IN ('', 'schedule', 'hand_over', 'manager', 'opinion'));

CREATE INDEX agent_sessions_opinion_of_idx ON agent_sessions (opinion_of) WHERE opinion_of IS NOT NULL;

-- +goose Down
DELETE FROM agent_sessions WHERE opinion_of IS NOT NULL;

DROP INDEX agent_sessions_opinion_of_idx;

ALTER TABLE agent_sessions
    DROP CONSTRAINT agent_sessions_begun_by_check,
    ADD CONSTRAINT agent_sessions_begun_by_check CHECK (begun_by IN ('', 'schedule', 'hand_over', 'manager')),
    DROP COLUMN opinion_on,
    DROP COLUMN opinion_at,
    DROP COLUMN opinion_of;
