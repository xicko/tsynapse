-- +goose Up
CREATE TABLE places (
    id uuid PRIMARY KEY,
    name text,
    is_home boolean NOT NULL DEFAULT false,
    home_chosen boolean NOT NULL DEFAULT false,
    empty_since timestamptz
);

CREATE TABLE place_addresses (
    place_id uuid NOT NULL REFERENCES places (id) ON DELETE CASCADE,
    device_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    address inet NOT NULL,
    PRIMARY KEY (place_id, device_id)
);

-- +goose Down
DROP TABLE place_addresses;

DROP TABLE places;
