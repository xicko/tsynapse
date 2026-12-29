-- +goose Up
CREATE TABLE notification_kept_kinds (
    platform text NOT NULL,
    app_id text NOT NULL,
    channel_id text NOT NULL,
    kept_at timestamptz NOT NULL,
    PRIMARY KEY (platform, app_id, channel_id)
);

-- +goose Down
DROP TABLE notification_kept_kinds;
