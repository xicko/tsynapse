-- name: ListGrants :many
SELECT node_id FROM device_adb_grants WHERE device_id = @device_id ORDER BY allowed_at, node_id;

-- name: StoreGrant :exec
INSERT INTO device_adb_grants (device_id, node_id, allowed_at)
VALUES (@device_id, @node_id, @allowed_at)
ON CONFLICT (device_id, node_id) DO NOTHING;

-- name: RemoveGrant :exec
DELETE FROM device_adb_grants WHERE device_id = @device_id AND node_id = @node_id;
