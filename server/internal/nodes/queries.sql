-- name: ListNodes :many
SELECT * FROM nodes WHERE removed_at IS NULL ORDER BY name;

-- name: ConnectNode :one
INSERT INTO nodes (id, name, version, os, arch, capabilities, unavailable, update_state, update_reason, connected_at)
VALUES (@id, @name, @version, @os, @arch, @capabilities, @unavailable, @update_state, @update_reason, now())
ON CONFLICT (id) DO UPDATE
SET name = excluded.name,
    version = excluded.version,
    os = excluded.os,
    arch = excluded.arch,
    capabilities = excluded.capabilities,
    unavailable = excluded.unavailable,
    update_state = excluded.update_state,
    update_reason = excluded.update_reason,
    connected_at = now(),
    disconnected_at = NULL,
    removed_at = NULL
RETURNING updates_held;

-- name: StoreOffer :exec
UPDATE nodes SET capabilities = @capabilities, unavailable = @unavailable WHERE id = @id;

-- name: StoreUpdate :exec
UPDATE nodes SET update_state = @update_state, update_reason = @update_reason WHERE id = @id;

-- name: StoreDisks :exec
UPDATE nodes SET disks = @disks, disks_at = @disks_at::timestamptz WHERE id = @id;

-- name: KeepDiskRoom :exec
INSERT INTO node_disk_rooms (node_id, name, minute, free_bytes)
VALUES (@node_id, @name, @minute, @free_bytes)
ON CONFLICT (node_id, name, minute) DO UPDATE SET free_bytes = excluded.free_bytes;

-- name: ForgetOldDiskRooms :exec
DELETE FROM node_disk_rooms WHERE minute < @kept_from;

-- name: ListDiskRooms :many
SELECT name, minute, free_bytes
FROM node_disk_rooms
WHERE node_id = @node_id AND minute > @after AND minute <= @until
ORDER BY name, minute;

-- name: HoldUpdates :exec
UPDATE nodes SET updates_held = @updates_held WHERE id = @id;

-- name: DisconnectNode :exec
UPDATE nodes SET disconnected_at = now() WHERE id = $1;

-- name: RemoveNode :exec
UPDATE nodes SET removed_at = @removed_at::timestamptz, asked_about = '{}', updates_held = false WHERE id = @id;

-- name: RememberQuestions :exec
UPDATE nodes SET asked_about = @asked_about WHERE id = @id;

-- name: RemoveGrantsOfNode :exec
DELETE FROM node_grants WHERE node_id = $1;

-- name: ListOpenNodeIDs :many
SELECT id FROM nodes WHERE disconnected_at IS NULL;

-- name: ClaimName :one
INSERT INTO trusted_node_names (name, node_id) VALUES ($1, $2)
ON CONFLICT (name) DO UPDATE SET name = excluded.name
RETURNING node_id;

-- name: ListClaimedNames :many
SELECT name, node_id FROM trusted_node_names;

-- name: ForgetOtherNames :exec
DELETE FROM trusted_node_names WHERE NOT name = ANY(@listed::text[]);

-- name: FindNode :one
SELECT * FROM nodes WHERE id = $1 AND removed_at IS NULL;

-- name: HasLinked :one
SELECT EXISTS (SELECT 1 FROM nodes WHERE id = $1);

-- name: FindClaimedName :one
SELECT node_id FROM trusted_node_names WHERE name = $1;

-- name: ListGrants :many
SELECT * FROM node_grants ORDER BY node_id, capability;

-- name: ListGrantsOfNode :many
SELECT * FROM node_grants WHERE node_id = $1 ORDER BY capability;

-- name: AddGrant :execrows
INSERT INTO node_grants (node_id, capability, granted_by_login, granted_by_device, granted_by_name, granted_at)
VALUES (@node_id, @capability, @granted_by_login, @granted_by_device, @granted_by_name, @granted_at)
ON CONFLICT (node_id, capability) DO NOTHING;

-- name: RemoveGrant :execrows
DELETE FROM node_grants WHERE node_id = $1 AND capability = $2;

-- name: KeepHubKey :one
UPDATE hub_identity SET signing_seed = coalesce(signing_seed, @fresh::bytea) RETURNING signing_seed;
