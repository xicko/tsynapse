-- name: ListTerminals :many
SELECT * FROM terminals ORDER BY id;

-- name: KeepTerminal :exec
INSERT INTO terminals (id, node_id, device_id, owner, directory, created_at)
VALUES (@id, @node_id, @device_id, @owner, @directory, @created_at);

-- name: ForgetTerminal :exec
DELETE FROM terminals WHERE id = $1;
