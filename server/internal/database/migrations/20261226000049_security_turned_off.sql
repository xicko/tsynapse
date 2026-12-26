-- +goose Up
ALTER TABLE security_events ADD COLUMN turned_off text NOT NULL DEFAULT '';

-- +goose Down
DELETE FROM security_events WHERE turned_off <> '';
ALTER TABLE security_events DROP COLUMN turned_off;
