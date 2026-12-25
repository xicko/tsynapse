-- +goose Up
ALTER TABLE settings ADD COLUMN sum_up_notifications boolean NOT NULL DEFAULT false;

ALTER TABLE app_icons ADD COLUMN category text;
UPDATE app_icons SET recheck_at = now();

CREATE TABLE notification_summaries (
    id       uuid        PRIMARY KEY DEFAULT uuidv7(),
    begun_at timestamptz NOT NULL
);

CREATE TABLE notification_summary_apps (
    platform   text        NOT NULL,
    app_id     text        NOT NULL,
    is_sent    boolean     NOT NULL,
    changed_at timestamptz NOT NULL,
    PRIMARY KEY (platform, app_id)
);

-- +goose Down
DROP TABLE notification_summary_apps;
DROP TABLE notification_summaries;
ALTER TABLE app_icons DROP COLUMN category;
ALTER TABLE settings DROP COLUMN sum_up_notifications;
