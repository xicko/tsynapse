-- +goose Up
CREATE TABLE security_login_keys (
    device_id text NOT NULL,
    fingerprint text NOT NULL,
    first_heard_at timestamptz NOT NULL,
    heard_at timestamptz NOT NULL,
    used_at timestamptz,
    PRIMARY KEY (device_id, fingerprint)
);

CREATE INDEX security_login_keys_fingerprint ON security_login_keys (fingerprint);

-- +goose Down
DROP TABLE security_login_keys;
