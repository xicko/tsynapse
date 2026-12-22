-- name: ListAgentSessions :many
SELECT * FROM agent_sessions WHERE id < sqlc.arg('before') ORDER BY id DESC LIMIT sqlc.arg('row_limit');
