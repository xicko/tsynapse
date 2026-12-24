-- +goose Up
ALTER TABLE devices
    ADD COLUMN joined_at timestamptz,
    ADD COLUMN is_exit_node boolean NOT NULL DEFAULT false,
    ADD COLUMN offered_networks cidr[] NOT NULL DEFAULT '{}';

CREATE TABLE device_places (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    place_id uuid NOT NULL,
    address inet NOT NULL,
    seen_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE device_places;

ALTER TABLE devices
    DROP COLUMN offered_networks,
    DROP COLUMN is_exit_node,
    DROP COLUMN joined_at;
