-- name: ListFiles :many
SELECT * FROM files
WHERE completed_at IS NOT NULL AND id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit');
