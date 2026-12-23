-- +goose Up
ALTER TABLE files ADD COLUMN warned_at timestamptz;

UPDATE files
SET expires_at = completed_at + make_interval(secs => greatest(keep_seconds, 30 * 24 * 60 * 60))
WHERE recipient_id IS NOT NULL
  AND delivered_at IS NULL
  AND completed_at IS NOT NULL
  AND keep_seconds IS NOT NULL;

-- +goose Down
ALTER TABLE files DROP COLUMN warned_at;
