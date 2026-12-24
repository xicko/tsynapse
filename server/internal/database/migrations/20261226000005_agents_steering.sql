-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN effort text NOT NULL DEFAULT '',
    ADD COLUMN begun_model text NOT NULL DEFAULT '',
    ADD COLUMN begun_effort text NOT NULL DEFAULT '',
    ADD COLUMN begun_policy text NOT NULL DEFAULT '',
    ADD COLUMN settings_event bigint NOT NULL DEFAULT 0,
    ADD COLUMN room_used bigint NOT NULL DEFAULT 0 CHECK (room_used >= 0),
    ADD COLUMN room_size bigint NOT NULL DEFAULT 0 CHECK (room_size >= 0);

UPDATE agent_sessions SET begun_model = model, begun_policy = approval_policy;

-- +goose Down
ALTER TABLE agent_sessions
    DROP COLUMN room_size,
    DROP COLUMN room_used,
    DROP COLUMN settings_event,
    DROP COLUMN begun_policy,
    DROP COLUMN begun_effort,
    DROP COLUMN begun_model,
    DROP COLUMN effort;
