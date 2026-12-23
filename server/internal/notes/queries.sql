-- name: ListNotes :many
SELECT * FROM notes
WHERE id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: CreateNote :one
INSERT INTO notes (device_id, device_name, body, created_at, idempotency_key)
VALUES ($1, $2, $3, $4, sqlc.narg('idempotency_key'))
ON CONFLICT (device_id, idempotency_key) WHERE idempotency_key IS NOT NULL DO NOTHING
RETURNING *;

-- name: GetRepeatedNote :one
SELECT * FROM notes
WHERE device_id = $1 AND idempotency_key = sqlc.arg('idempotency_key')::text;

-- name: DeleteNote :execrows
DELETE FROM notes WHERE id = $1;
