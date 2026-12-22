-- name: ListNotes :many
SELECT * FROM notes
WHERE id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: CreateNote :one
INSERT INTO notes (device_id, device_name, body, created_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: DeleteNote :execrows
DELETE FROM notes WHERE id = $1;
