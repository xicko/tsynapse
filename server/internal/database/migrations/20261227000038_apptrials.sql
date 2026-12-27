-- +goose Up
CREATE TABLE app_runs (
    device_id         text        PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    version_code      bigint      NOT NULL,
    follows           boolean     NOT NULL,
    knows_ends        boolean     NOT NULL,
    on_screen_seconds bigint      NOT NULL,
    quiet_seconds     bigint      NOT NULL,
    bad_ends          integer     NOT NULL,
    reported_at       timestamptz NOT NULL
);

CREATE TABLE app_trials (
    version_code bigint      PRIMARY KEY,
    state        text        NOT NULL CHECK (state IN ('trying', 'silent', 'passed', 'failed', 'given')),
    began_at     timestamptz NOT NULL,
    device_id    text        REFERENCES devices (id) ON DELETE SET NULL,
    turn_at      timestamptz,
    heard        boolean     NOT NULL DEFAULT false
);

-- +goose Down
DROP TABLE app_trials;
DROP TABLE app_runs;
