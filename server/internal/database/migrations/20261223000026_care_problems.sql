-- +goose Up
CREATE TABLE problems (
    kind       text        NOT NULL,
    subject    text        NOT NULL,
    device_id  text        NOT NULL,
    level      integer     NOT NULL CHECK (level > 0),
    urgent     boolean     NOT NULL,
    title      text        NOT NULL,
    detail     text        NOT NULL,
    action     text        NOT NULL,
    over       text        NOT NULL,
    since      timestamptz NOT NULL,
    solved_at  timestamptz,
    told_at    timestamptz,
    told_level integer     NOT NULL,
    awaits_end boolean     NOT NULL,
    PRIMARY KEY (kind, subject)
);

CREATE TABLE muted_problem_kinds (
    kind     text        PRIMARY KEY,
    muted_at timestamptz NOT NULL
);

CREATE TABLE hub_starts (
    id         uuid        PRIMARY KEY,
    version    text        NOT NULL,
    started_at timestamptz NOT NULL,
    ended_at   timestamptz,
    reason     text        NOT NULL DEFAULT ''
);

CREATE INDEX hub_starts_started_idx ON hub_starts (started_at DESC);

-- +goose Down
DROP TABLE hub_starts;
DROP TABLE muted_problem_kinds;
DROP TABLE problems;
