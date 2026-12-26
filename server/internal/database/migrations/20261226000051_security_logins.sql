-- +goose Up
ALTER TABLE security_events
    ADD COLUMN service text NOT NULL DEFAULT '',
    ADD COLUMN address text NOT NULL DEFAULT '';

CREATE INDEX security_events_source ON security_events (device_id, kind, other_device_id, address, last_at);
CREATE INDEX security_events_owed ON security_events (last_at, id) WHERE is_owed;

CREATE TABLE security_logins (
    device_id text NOT NULL,
    at timestamptz NOT NULL,
    address text NOT NULL,
    service text NOT NULL,
    noted_at timestamptz NOT NULL,
    PRIMARY KEY (device_id, at, address, service)
);

CREATE INDEX security_logins_noted ON security_logins (noted_at);

-- +goose Down
DROP TABLE security_logins;
DROP INDEX security_events_owed;
DROP INDEX security_events_source;
ALTER TABLE security_events
    DROP COLUMN address,
    DROP COLUMN service;
