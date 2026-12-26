-- name: ListTerminals :many
SELECT * FROM terminals ORDER BY id;

-- name: KeepTerminal :exec
INSERT INTO terminals (id, node_id, device_id, owner, directory, created_at, request_key)
VALUES (@id, @node_id, @device_id, @owner, @directory, @created_at, @request_key);

-- name: ForgetTerminal :exec
DELETE FROM terminals WHERE id = $1;
