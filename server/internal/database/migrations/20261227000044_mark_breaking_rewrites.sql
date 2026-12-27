-- +goose Up
INSERT INTO breaking_migrations (version)
VALUES (20261226000007), (20261226000013)
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM breaking_migrations WHERE version IN (20261226000007, 20261226000013);
