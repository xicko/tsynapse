-- +goose Up
CREATE TABLE mock_locations (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    revision bigint NOT NULL,
    first_revision bigint NOT NULL,
    phone_revision bigint NOT NULL DEFAULT 0,
    state text NOT NULL,
    problem text NOT NULL DEFAULT '',
    points jsonb NOT NULL,
    meters_per_second double precision NOT NULL,
    repeat text NOT NULL,
    is_paused boolean NOT NULL DEFAULT false,
    travelled double precision NOT NULL DEFAULT 0,
    since timestamptz NOT NULL,
    asked_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    starter_name text NOT NULL,
    session_id uuid
);

CREATE INDEX mock_locations_session_idx ON mock_locations (session_id) WHERE session_id IS NOT NULL;

-- +goose Down
DROP TABLE mock_locations;
