-- name: ListNodes :many
SELECT * FROM nodes ORDER BY connected DESC, name;

-- name: ConnectNode :exec
INSERT INTO nodes (id, name, version, os, arch, capabilities, connected, connected_at)
VALUES ($1, $2, $3, $4, $5, $6, true, now())
ON CONFLICT (id) DO UPDATE
SET name = excluded.name,
    version = excluded.version,
    os = excluded.os,
    arch = excluded.arch,
    capabilities = excluded.capabilities,
    connected = true,
    connected_at = now(),
    disconnected_at = NULL;

-- name: DisconnectNode :exec
UPDATE nodes SET connected = false, disconnected_at = now() WHERE id = $1;

-- name: DisconnectOtherNodes :exec
UPDATE nodes SET connected = false, disconnected_at = now()
WHERE connected AND NOT id = ANY(@linked::text[]);

-- name: ClaimName :one
INSERT INTO trusted_node_names (name, node_id) VALUES ($1, $2)
ON CONFLICT (name) DO UPDATE SET name = excluded.name
RETURNING node_id;

-- name: ListClaimedNames :many
SELECT name, node_id FROM trusted_node_names;

-- name: ForgetOtherNames :exec
DELETE FROM trusted_node_names WHERE NOT name = ANY(@listed::text[]);
