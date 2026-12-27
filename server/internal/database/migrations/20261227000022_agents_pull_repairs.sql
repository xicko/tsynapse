-- +goose Up
CREATE TABLE agent_pull_repairs (
    project_id      uuid        NOT NULL REFERENCES agent_projects (id) ON DELETE CASCADE,
    number          bigint      NOT NULL,
    title           text        NOT NULL,
    node_id         text        NOT NULL REFERENCES nodes (id) ON DELETE CASCADE,
    directory       text        NOT NULL,
    provider        text        NOT NULL,
    model           text        NOT NULL,
    effort          text        NOT NULL,
    approval_policy text        NOT NULL,
    login           text        NOT NULL,
    device_id       text        NOT NULL,
    turned_on_by    text        NOT NULL,
    turned_on_at    timestamptz NOT NULL,
    look_at         timestamptz NOT NULL,
    seen_at         timestamptz NOT NULL,
    read_through    timestamptz NOT NULL,
    repairs         integer     NOT NULL DEFAULT 0,
    repaired_head   text        NOT NULL DEFAULT '',
    answered_head   text        NOT NULL DEFAULT '',
    session_id      uuid        REFERENCES agent_sessions (id) ON DELETE SET NULL,
    run_id          uuid,
    run_text        text        NOT NULL DEFAULT '',
    run_from        text        NOT NULL DEFAULT '',
    run_begun       boolean     NOT NULL DEFAULT false,
    PRIMARY KEY (project_id, number)
);

CREATE INDEX agent_pull_repairs_session_id_idx ON agent_pull_repairs (session_id);

ALTER TABLE agent_sessions
    DROP CONSTRAINT agent_sessions_begun_by_check,
    ADD CONSTRAINT agent_sessions_begun_by_check CHECK (begun_by IN ('', 'schedule', 'hand_over', 'manager', 'opinion', 'rule', 'repair'));

-- +goose Down
UPDATE agent_sessions SET begun_by = 'schedule' WHERE begun_by = 'repair';

ALTER TABLE agent_sessions
    DROP CONSTRAINT agent_sessions_begun_by_check,
    ADD CONSTRAINT agent_sessions_begun_by_check CHECK (begun_by IN ('', 'schedule', 'hand_over', 'manager', 'opinion', 'rule'));

DROP TABLE agent_pull_repairs;
