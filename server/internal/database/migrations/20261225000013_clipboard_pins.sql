-- +goose Up
CREATE TABLE clip_pins (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    login text NOT NULL,
    device_id text NOT NULL,
    device_name text NOT NULL,
    text text NOT NULL,
    pinned_at timestamptz NOT NULL
);

CREATE UNIQUE INDEX clip_pins_login_text ON clip_pins (login, md5(text));

-- +goose Down
DROP TABLE clip_pins;
