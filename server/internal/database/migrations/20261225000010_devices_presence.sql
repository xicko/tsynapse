-- +goose Up
CREATE TABLE device_presence (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    state text NOT NULL CHECK (state IN ('home', 'away', 'unknown')),
    since timestamptz NOT NULL,
    is_carried boolean NOT NULL DEFAULT false,
    is_chosen boolean NOT NULL DEFAULT false
);

CREATE UNIQUE INDEX device_presence_carried ON device_presence (is_carried) WHERE is_carried;

-- +goose Down
DROP TABLE device_presence;
