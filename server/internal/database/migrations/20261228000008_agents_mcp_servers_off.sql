-- +goose Up
CREATE TABLE agent_mcp_servers_off (
    node_id text NOT NULL,
    provider text NOT NULL,
    name text NOT NULL,
    PRIMARY KEY (node_id, provider, name),
    CHECK (name <> '')
);

-- +goose Down
DROP TABLE agent_mcp_servers_off;
