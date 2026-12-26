-- name: ListPins :many
SELECT * FROM clip_pins
WHERE login = sqlc.arg('login') AND id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: FindPin :one
SELECT * FROM clip_pins
WHERE login = sqlc.arg('login') AND md5(text) = md5(sqlc.arg('text')::text);

-- name: CreatePin :one
INSERT INTO clip_pins (login, device_id, device_name, text, pinned_at)
SELECT sqlc.arg('login'), sqlc.arg('device_id'), sqlc.arg('device_name'), sqlc.arg('text'), sqlc.arg('pinned_at')
WHERE (SELECT count(*) FROM clip_pins WHERE login = sqlc.arg('login')) < sqlc.arg('most')::bigint
ON CONFLICT (login, md5(text)) DO NOTHING
RETURNING *;

-- name: DeletePin :execrows
DELETE FROM clip_pins WHERE login = $1 AND id = $2;
