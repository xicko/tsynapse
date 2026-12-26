-- +goose Up
ALTER TABLE test_phone_uses
    ADD COLUMN is_simulated boolean NOT NULL DEFAULT false,
    DROP CONSTRAINT test_phone_uses_device_id_fkey;

DROP INDEX test_phone_uses_device_idx;
CREATE UNIQUE INDEX test_phone_uses_device_idx ON test_phone_uses (device_id) WHERE ended_at IS NULL AND NOT is_simulated;

-- +goose Down
DELETE FROM test_phone_uses WHERE is_simulated OR device_id NOT IN (SELECT device_id FROM test_phones);
DROP INDEX test_phone_uses_device_idx;
CREATE UNIQUE INDEX test_phone_uses_device_idx ON test_phone_uses (device_id) WHERE ended_at IS NULL;
ALTER TABLE test_phone_uses
    ADD CONSTRAINT test_phone_uses_device_id_fkey FOREIGN KEY (device_id) REFERENCES test_phones (device_id) ON DELETE CASCADE,
    DROP COLUMN is_simulated;
