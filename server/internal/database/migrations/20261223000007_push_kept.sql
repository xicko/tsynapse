-- +goose Up
CREATE TABLE push_kept (
    id         uuid        NOT NULL,
    provider   text        NOT NULL,
    device_id  text        NOT NULL,
    content    jsonb       NOT NULL,
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (id, provider, device_id)
);

-- +goose Down
DROP TABLE push_kept;
