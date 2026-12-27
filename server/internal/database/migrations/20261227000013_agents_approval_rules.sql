-- +goose Up
CREATE TABLE agent_approval_rules (
    id            uuid        PRIMARY KEY,
    key           text        NOT NULL UNIQUE,
    line          text        NOT NULL,
    repository    text        NOT NULL,
    main          text        NOT NULL,
    folder        text        NOT NULL,
    made_by       text        NOT NULL,
    made_by_login text        NOT NULL,
    made_at       timestamptz NOT NULL,
    used_at       timestamptz NOT NULL,
    uses          bigint      NOT NULL DEFAULT 0
);

CREATE TABLE agent_approval_rule_nodes (
    rule_id uuid NOT NULL REFERENCES agent_approval_rules (id) ON DELETE CASCADE,
    node_id text NOT NULL REFERENCES nodes (id) ON DELETE CASCADE,
    PRIMARY KEY (rule_id, node_id)
);

ALTER TABLE agent_approvals
    ADD COLUMN command jsonb,
    ADD COLUMN rule_id uuid;

-- +goose Down
ALTER TABLE agent_approvals
    DROP COLUMN rule_id,
    DROP COLUMN command;
DROP TABLE agent_approval_rule_nodes;
DROP TABLE agent_approval_rules;
