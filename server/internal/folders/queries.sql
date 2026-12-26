-- name: ListFolders :many
SELECT * FROM folders ORDER BY lower(name), id;

-- name: FindFolder :one
SELECT * FROM folders WHERE id = $1;

-- name: AddFolder :one
INSERT INTO folders (id, name, created_at) VALUES ($1, $2, $3) RETURNING *;

-- name: RenameFolder :exec
UPDATE folders SET name = $2 WHERE id = $1;

-- name: RemoveFolder :execrows
DELETE FROM folders WHERE id = $1;

-- name: ListFolderComputers :many
SELECT computer.*, engine.problem AS engine_problem, engine.engine_id
FROM folder_computers AS computer
LEFT JOIN folder_engines AS engine USING (node_id)
WHERE computer.folder_id = ANY(sqlc.arg('folder_ids')::uuid[])
ORDER BY computer.added_at, computer.joining;

-- name: AddFolderComputer :exec
INSERT INTO folder_computers (folder_id, node_id, path, joining, may_hold_files, added_at) VALUES ($1, $2, $3, $4, $5, $6);

-- name: TakeOutFolderComputers :exec
DELETE FROM folder_computers WHERE folder_id = $1 AND node_id = ANY(sqlc.arg('node_ids')::text[]);

-- name: ListFoldersOfNode :many
SELECT folder.name, computer.*
FROM folder_computers AS computer
JOIN folders AS folder ON folder.id = computer.folder_id
WHERE computer.node_id = $1
ORDER BY folder.id;

-- name: ListFolderPeers :many
SELECT peer.folder_id, peer.node_id, engine.engine_id::text AS engine_id, engine.port
FROM folder_computers AS own
JOIN folder_computers AS peer ON peer.folder_id = own.folder_id AND peer.node_id <> own.node_id
JOIN folder_engines AS engine ON engine.node_id = peer.node_id AND engine.engine_id IS NOT NULL
WHERE own.node_id = $1
ORDER BY peer.folder_id, peer.node_id;

-- name: ListNodesBesideNode :many
SELECT DISTINCT peer.node_id
FROM folder_computers AS own
JOIN folder_computers AS peer ON peer.folder_id = own.folder_id AND peer.node_id <> own.node_id
WHERE own.node_id = $1;

-- name: NoteFolderEngine :one
INSERT INTO folder_engines AS engine (node_id, engine_id, port)
VALUES ($1, $2, $3)
ON CONFLICT (node_id) DO UPDATE SET engine_id = excluded.engine_id, port = excluded.port
RETURNING NOT EXISTS (
    SELECT 1 FROM folder_engines AS before
    WHERE before.node_id = engine.node_id
        AND before.engine_id IS NOT DISTINCT FROM engine.engine_id
        AND before.port IS NOT DISTINCT FROM engine.port
) AS is_changed;

-- name: NoteFolderEngineProblem :execrows
INSERT INTO folder_engines AS engine (node_id, problem)
VALUES ($1, $2)
ON CONFLICT (node_id) DO UPDATE SET problem = excluded.problem
WHERE engine.problem IS DISTINCT FROM excluded.problem;

-- name: NoteFolderComputer :execrows
UPDATE folder_computers
SET is_kept = sqlc.arg('is_kept')::boolean, problem = sqlc.narg('problem')::text
WHERE folder_id = $1 AND node_id = $2 AND joining = $3
    AND (is_kept, problem) IS DISTINCT FROM (sqlc.arg('is_kept')::boolean, sqlc.narg('problem')::text);
