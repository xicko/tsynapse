-- +goose Up
CREATE TABLE agent_limit_use (
    account_id text NOT NULL REFERENCES agent_accounts (id) ON DELETE CASCADE,
    name text NOT NULL,
    at timestamptz NOT NULL,
    points double precision NOT NULL,
    PRIMARY KEY (account_id, name, at)
);

-- +goose Down
DROP TABLE agent_limit_use;
