-- name: ListLimits :many
SELECT * FROM agent_limits WHERE percent IS NOT NULL ORDER BY node_id;

-- name: FindLimit :one
SELECT percent FROM agent_limits WHERE node_id = $1;

-- name: SaveLimit :one
INSERT INTO agent_limits (node_id, percent, changed_at)
SELECT nodes.id, sqlc.narg('percent')::integer, sqlc.arg('changed_at')::timestamptz
FROM nodes
WHERE nodes.id = sqlc.arg('node_id')
ON CONFLICT (node_id) DO UPDATE
SET percent = excluded.percent, changed_at = excluded.changed_at, paused_at = NULL, former_percent = NULL
RETURNING *;

-- name: PauseAll :many
INSERT INTO agent_limits (node_id, percent, changed_at, paused_at)
SELECT nodes.id, 0, sqlc.arg('paused_at')::timestamptz, sqlc.arg('paused_at')::timestamptz
FROM nodes
WHERE sqlc.arg('capability')::text = ANY (nodes.capabilities) AND nodes.removed_at IS NULL
ON CONFLICT (node_id) DO UPDATE
SET former_percent = agent_limits.percent, percent = 0, changed_at = excluded.changed_at, paused_at = excluded.paused_at
WHERE agent_limits.percent IS DISTINCT FROM 0
RETURNING *;

-- name: TakeBackPause :many
UPDATE agent_limits
SET percent = former_percent, former_percent = NULL, paused_at = NULL
WHERE node_id = ANY (sqlc.arg('node_ids')::text[]) AND paused_at IS NOT NULL
RETURNING *;

-- name: ResumeAll :many
UPDATE agent_limits
SET percent = former_percent, former_percent = NULL, paused_at = NULL, changed_at = sqlc.arg('changed_at')::timestamptz
WHERE paused_at IS NOT NULL
RETURNING *;
