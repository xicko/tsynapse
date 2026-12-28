-- name: ListTags :many
SELECT * FROM tags
WHERE id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListTagNames :many
SELECT id, name FROM tags ORDER BY id DESC LIMIT sqlc.arg('row_limit')::bigint;

-- name: FindTag :one
SELECT * FROM tags WHERE id = $1;

-- name: FindTagByCode :one
SELECT * FROM tags WHERE code_hash = $1;

-- name: CreateTag :one
INSERT INTO tags (name, code_hash, action, created_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ChangeTag :one
UPDATE tags
SET name = coalesce(sqlc.narg('name'), name),
    action = coalesce(sqlc.narg('action'), action)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: ClaimTap :execrows
UPDATE tags SET last_tapped_at = sqlc.arg('tapped_at')::timestamptz
WHERE id = sqlc.arg('id')
  AND (last_tapped_at IS NULL OR last_tapped_at <= sqlc.arg('rested_at')::timestamptz);

-- name: ReleaseTap :exec
UPDATE tags SET last_tapped_at = sqlc.narg('before')::timestamptz
WHERE id = sqlc.arg('id') AND last_tapped_at = sqlc.arg('tapped_at')::timestamptz;

-- name: DeleteTag :execrows
DELETE FROM tags WHERE id = $1;
