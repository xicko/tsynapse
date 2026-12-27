-- +goose Up
CREATE TABLE agent_pull_merges (
    project_id   uuid        NOT NULL REFERENCES agent_projects (id) ON DELETE CASCADE,
    number       bigint      NOT NULL,
    title        text        NOT NULL,
    node_id      text        NOT NULL REFERENCES nodes (id) ON DELETE CASCADE,
    directory    text        NOT NULL,
    head         text        NOT NULL,
    base         text        NOT NULL,
    method       text        NOT NULL,
    login        text        NOT NULL,
    device_id    text        NOT NULL,
    turned_on_by text        NOT NULL,
    turned_on_at timestamptz NOT NULL,
    checks       bigint      NOT NULL,
    fewer_since  timestamptz,
    at_github    boolean     NOT NULL DEFAULT false,
    told_github  boolean     NOT NULL DEFAULT false,
    refusals     integer     NOT NULL DEFAULT 0,
    look_at      timestamptz NOT NULL,
    seen_at      timestamptz NOT NULL,
    PRIMARY KEY (project_id, number)
);

-- +goose Down
DROP TABLE agent_pull_merges;
