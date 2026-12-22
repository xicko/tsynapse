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
