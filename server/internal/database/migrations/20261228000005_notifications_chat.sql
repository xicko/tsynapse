-- +goose Up
ALTER TABLE notifications ADD COLUMN chat_id uuid;

-- +goose Down
ALTER TABLE notifications DROP COLUMN chat_id;
