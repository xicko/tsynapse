-- +goose Up
ALTER TABLE notifications
    ADD COLUMN category text,
    ADD COLUMN ending text CHECK (ending IN ('opened', 'swiped', 'by-app', 'answered'));

-- +goose Down
ALTER TABLE notifications
    DROP COLUMN ending,
    DROP COLUMN category;
