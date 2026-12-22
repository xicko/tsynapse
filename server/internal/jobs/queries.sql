-- name: ListJobs :many
SELECT * FROM jobs WHERE id < sqlc.arg('before') ORDER BY id DESC LIMIT sqlc.arg('row_limit');
