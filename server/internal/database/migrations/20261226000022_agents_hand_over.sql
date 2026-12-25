-- +goose Up
CREATE TABLE agent_hand_over_rules (
    provider text PRIMARY KEY,
    target text NOT NULL,
    enabled boolean NOT NULL DEFAULT false,
    model text NOT NULL DEFAULT '',
    effort text NOT NULL DEFAULT '',
    approval_policy text NOT NULL DEFAULT '',
    CHECK (target <> '' AND target <> provider)
);

ALTER TABLE agent_sessions
    ADD COLUMN hands_over text NOT NULL DEFAULT '' CHECK (hands_over IN ('', 'on', 'off')),
    ADD COLUMN handed_from uuid,
    ADD COLUMN handed_for timestamptz,
    ADD COLUMN chain_id uuid;

CREATE INDEX agent_sessions_chain_idx ON agent_sessions (chain_id) WHERE chain_id IS NOT NULL;

-- +goose Down
DROP INDEX agent_sessions_chain_idx;

ALTER TABLE agent_sessions
    DROP COLUMN chain_id,
    DROP COLUMN handed_for,
    DROP COLUMN handed_from,
    DROP COLUMN hands_over;

DROP TABLE agent_hand_over_rules;
