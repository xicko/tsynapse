-- +goose Up
ALTER TABLE app_icons ADD COLUMN publisher text;
UPDATE app_icons SET recheck_at = now();

-- +goose Down
ALTER TABLE app_icons DROP COLUMN publisher;
