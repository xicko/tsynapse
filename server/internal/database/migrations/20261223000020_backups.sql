-- +goose Up
CREATE TABLE backup_settings (
    singleton   boolean     PRIMARY KEY DEFAULT true CHECK (singleton),
    enabled     boolean     NOT NULL DEFAULT true,
    hour        smallint    NOT NULL DEFAULT 4 CHECK (hour BETWEEN 0 AND 23),
    time_zone   text        NOT NULL DEFAULT 'UTC' CHECK (char_length(time_zone) BETWEEN 1 AND 100),
    kept        smallint    NOT NULL DEFAULT 7 CHECK (kept BETWEEN 2 AND 60),
    enabled_at  timestamptz NOT NULL DEFAULT now(),
    warned_at   timestamptz,
    tried_at    timestamptz
);

INSERT INTO backup_settings DEFAULT VALUES;

CREATE TABLE backup_runs (
    id            uuid        PRIMARY KEY,
    started_at    timestamptz NOT NULL,
    finished_at   timestamptz NOT NULL,
    name          text,
    size_bytes    bigint      NOT NULL DEFAULT 0 CHECK (size_bytes >= 0),
    files         bigint      NOT NULL DEFAULT 0 CHECK (files >= 0),
    lost_files    bigint      NOT NULL DEFAULT 0 CHECK (lost_files >= 0),
    damaged_files bigint      NOT NULL DEFAULT 0 CHECK (damaged_files >= 0),
    problem       text        CHECK (char_length(problem) BETWEEN 1 AND 1000),
    CHECK (name IS NOT NULL OR problem IS NOT NULL)
);

CREATE INDEX backup_runs_finished_idx ON backup_runs (finished_at DESC);

-- +goose Down
DROP TABLE backup_runs;
DROP TABLE backup_settings;
