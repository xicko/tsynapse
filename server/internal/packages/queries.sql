-- name: FindLists :one
SELECT * FROM package_lists WHERE node_id = $1;

-- name: SaveLists :exec
INSERT INTO package_lists (node_id, lists, read_at)
VALUES (@node_id, @lists, @read_at)
ON CONFLICT (node_id) DO UPDATE SET lists = excluded.lists, read_at = excluded.read_at;

-- name: ListFresh :many
SELECT node_id FROM package_lists WHERE read_at > @since;

-- name: ListComputers :many
SELECT package_lists.node_id, package_lists.lists, package_lists.read_at, nodes.name, nodes.os
FROM package_lists
JOIN nodes ON nodes.id = package_lists.node_id
ORDER BY nodes.name, package_lists.node_id;

-- name: ForgetLists :execrows
DELETE FROM package_lists WHERE node_id = $1;

-- name: ForgetSilent :exec
DELETE FROM package_lists WHERE read_at < @before;
