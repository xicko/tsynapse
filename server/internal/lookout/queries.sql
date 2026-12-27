-- name: GetLookout :one
SELECT * FROM lookout;

-- name: ChangeLookout :exec
UPDATE lookout
SET enabled = @enabled,
    chosen_id = sqlc.narg('chosen_id'),
    entrusted_id = NULL;

-- name: Entrust :execrows
UPDATE lookout SET entrusted_id = sqlc.narg('entrusted_id')
WHERE enabled AND chosen_id IS NOT DISTINCT FROM sqlc.narg('chosen_id');
