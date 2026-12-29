-- +goose Up
CREATE TABLE agent_templates (
    id              uuid        PRIMARY KEY,
    name            text        NOT NULL,
    prompt          text        NOT NULL,
    approval_policy text        NOT NULL,
    plan_first      boolean     NOT NULL,
    targets         jsonb       NOT NULL,
    changed_at      timestamptz NOT NULL
);

CREATE UNIQUE INDEX agent_templates_name_idx ON agent_templates (lower(name));

-- +goose Down
DROP TABLE agent_templates;
