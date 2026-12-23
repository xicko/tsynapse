-- +goose Up
CREATE TABLE notification_senders (
    device_id text PRIMARY KEY,
    state text NOT NULL,
    state_since timestamptz NOT NULL,
    told_at timestamptz,
    waiting bigint NOT NULL DEFAULT 0,
    waiting_since timestamptz,
    left_out bigint NOT NULL DEFAULT 0,
    left_out_since timestamptz,
    last_left_out_at timestamptz,
    last_shown_at timestamptz,
    last_heard_at timestamptz NOT NULL
);

ALTER TABLE mirror_queues ADD COLUMN left_out bigint NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE mirror_queues DROP COLUMN left_out;
DROP TABLE notification_senders;
