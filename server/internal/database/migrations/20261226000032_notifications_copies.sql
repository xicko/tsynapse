-- +goose Up
ALTER TABLE notifications ADD COLUMN copy_of uuid REFERENCES notifications (id) ON DELETE SET NULL;
CREATE INDEX notifications_copy_of_idx ON notifications (copy_of) WHERE copy_of IS NOT NULL;

CREATE TABLE notification_sharers (
    app            text        NOT NULL,
    device_id      text        NOT NULL,
    last_shared_at timestamptz NOT NULL,
    PRIMARY KEY (app, device_id)
);

-- +goose Down
DROP TABLE notification_sharers;
DROP INDEX notifications_copy_of_idx;
ALTER TABLE notifications DROP COLUMN copy_of;
