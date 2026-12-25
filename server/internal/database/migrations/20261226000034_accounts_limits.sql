-- +goose Up
CREATE TABLE agent_accounts (
    id           text        PRIMARY KEY,
    provider     text        NOT NULL,
    name         text        NOT NULL,
    organization text        NOT NULL,
    plan         text        NOT NULL,
    limits       jsonb       NOT NULL,
    credits      jsonb,
    measured_at  timestamptz NOT NULL
);

CREATE TABLE agent_account_places (
    node_id    text        NOT NULL,
    provider   text        NOT NULL,
    account_id text        REFERENCES agent_accounts (id) ON DELETE CASCADE,
    state      text        NOT NULL,
    problem    text        NOT NULL,
    checked_at timestamptz NOT NULL,
    PRIMARY KEY (node_id, provider)
);

CREATE INDEX agent_account_places_account_idx ON agent_account_places (account_id);

-- +goose Down
DROP TABLE agent_account_places;
DROP TABLE agent_accounts;
