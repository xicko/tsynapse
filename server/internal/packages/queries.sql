-- name: FindLists :one
SELECT * FROM package_lists WHERE node_id = $1;

-- name: SaveLists :exec
INSERT INTO package_lists (node_id, lists, read_at)
VALUES (@node_id, @lists, @read_at)
ON CONFLICT (node_id) DO UPDATE SET lists = excluded.lists, read_at = excluded.read_at;

-- name: ListFresh :many
SELECT node_id FROM package_lists WHERE read_at > @since;
