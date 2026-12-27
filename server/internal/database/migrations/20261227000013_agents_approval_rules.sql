-- +goose Up
CREATE TABLE agent_approval_rules (
    id         uuid        PRIMARY KEY,
    key        text        NOT NULL UNIQUE,
    node_id    text        NOT NULL REFERENCES nodes (id) ON DELETE CASCADE,
    line       text        NOT NULL,
    repository text        NOT NULL,
    main       text        NOT NULL,
    folder     text        NOT NULL,
    policy     text        NOT NULL,
    made_by    text        NOT NULL,
    made_at    timestamptz NOT NULL,
    used_at    timestamptz,
    uses       bigint      NOT NULL DEFAULT 0
);

CREATE INDEX agent_approval_rules_node_idx ON agent_approval_rules (node_id);

ALTER TABLE agent_approvals
    ADD COLUMN command jsonb,
    ADD COLUMN rule_id uuid;

-- +goose Down
ALTER TABLE agent_approvals
    DROP COLUMN rule_id,
    DROP COLUMN command;
DROP TABLE agent_approval_rules;
