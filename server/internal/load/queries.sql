-- name: ListLimits :many
SELECT * FROM agent_limits WHERE percent IS NOT NULL ORDER BY node_id;

-- name: FindLimit :one
SELECT percent FROM agent_limits WHERE node_id = $1;

-- name: SaveLimit :one
INSERT INTO agent_limits (node_id, percent, changed_at)
SELECT nodes.id, sqlc.narg('percent')::integer, sqlc.arg('changed_at')::timestamptz
FROM nodes
WHERE nodes.id = sqlc.arg('node_id')
ON CONFLICT (node_id) DO UPDATE SET percent = excluded.percent, changed_at = excluded.changed_at
RETURNING *;
