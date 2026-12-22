-- name: ListDevices :many
SELECT * FROM devices WHERE removed_at IS NULL ORDER BY name;
