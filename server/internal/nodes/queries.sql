-- name: ListNodes :many
SELECT * FROM nodes ORDER BY name;

-- name: ConnectNode :exec
INSERT INTO nodes (id, name, version, os, arch, capabilities, unavailable, connected_at)
VALUES (@id, @name, @version, @os, @arch, @capabilities, @unavailable, now())
ON CONFLICT (id) DO UPDATE
SET name = excluded.name,
    version = excluded.version,
    os = excluded.os,
    arch = excluded.arch,
    capabilities = excluded.capabilities,
    unavailable = excluded.unavailable,
    connected_at = now(),
    disconnected_at = NULL;

-- name: StoreOffer :exec
UPDATE nodes SET capabilities = @capabilities, unavailable = @unavailable WHERE id = @id;

-- name: DisconnectNode :exec
UPDATE nodes SET disconnected_at = now() WHERE id = $1;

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
