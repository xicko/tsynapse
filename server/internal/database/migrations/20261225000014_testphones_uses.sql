-- +goose Up
CREATE TABLE test_phones (
    device_id        text        PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    allowed_at       timestamptz NOT NULL,
    allowed_by_login text        NOT NULL,
    allowed_by_name  text        NOT NULL,
    rests_until      timestamptz
);

CREATE TABLE test_phone_uses (
    id         uuid        PRIMARY KEY,
    device_id  text        NOT NULL REFERENCES test_phones (device_id) ON DELETE CASCADE,
    session_id uuid        NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    began_at   timestamptz NOT NULL,
    used_at    timestamptz NOT NULL,
    ended_at   timestamptz,
    ended_by   text        NOT NULL DEFAULT '' CHECK (ended_by IN ('', 'agent', 'unused', 'session', 'owner')),
    CHECK ((ended_at IS NULL) = (ended_by = ''))
);

CREATE UNIQUE INDEX test_phone_uses_device_idx ON test_phone_uses (device_id) WHERE ended_at IS NULL;
CREATE UNIQUE INDEX test_phone_uses_session_idx ON test_phone_uses (session_id) WHERE ended_at IS NULL;
CREATE INDEX test_phone_uses_last_idx ON test_phone_uses (session_id, ended_at);

-- +goose Down
DROP TABLE test_phone_uses;
DROP TABLE test_phones;
