-- +goose Up
ALTER TABLE backup_settings
    ADD COLUMN restored_at   timestamptz,
    ADD COLUMN restored_from timestamptz;

ALTER TABLE agent_approval_rules ADD COLUMN off_since timestamptz;

-- +goose Down
ALTER TABLE agent_approval_rules DROP COLUMN off_since;

ALTER TABLE backup_settings
    DROP COLUMN restored_from,
    DROP COLUMN restored_at;
