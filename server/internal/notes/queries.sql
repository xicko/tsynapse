-- name: ListNotes :many
SELECT * FROM notes WHERE id < sqlc.arg('before') ORDER BY id DESC LIMIT sqlc.arg('row_limit');
