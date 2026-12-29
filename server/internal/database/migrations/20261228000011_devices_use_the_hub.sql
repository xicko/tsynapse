-- +goose Up
ALTER TABLE devices ADD COLUMN uses_hub boolean NOT NULL DEFAULT false;
UPDATE devices SET uses_hub = true
WHERE id IN (SELECT device_id FROM push_tokens UNION SELECT device_id FROM device_facts);
ALTER TABLE settings ADD COLUMN computers_approve boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE settings DROP COLUMN computers_approve;
ALTER TABLE devices DROP COLUMN uses_hub;
