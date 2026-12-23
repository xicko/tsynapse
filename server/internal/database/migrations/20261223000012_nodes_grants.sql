-- +goose Up
CREATE TABLE node_grants (
    node_id           text        NOT NULL REFERENCES nodes (id) ON DELETE CASCADE,
    capability        text        NOT NULL,
    granted_by_login  text        NOT NULL,
    granted_by_device text        NOT NULL,
    granted_by_name   text        NOT NULL,
    granted_at        timestamptz NOT NULL,
    PRIMARY KEY (node_id, capability)
);

-- +goose Down
DROP TABLE node_grants;
