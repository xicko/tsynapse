-- name: GetSettings :one
SELECT alerts_enabled, wake_enabled, agent_answer_minutes, updated_at FROM settings;

-- name: UpdateSettings :one
UPDATE settings
SET alerts_enabled = coalesce(sqlc.narg('alerts_enabled'), alerts_enabled),
    wake_enabled = coalesce(sqlc.narg('wake_enabled'), wake_enabled),
    agent_answer_minutes = coalesce(sqlc.narg('agent_answer_minutes'), agent_answer_minutes),
    updated_at = now()
RETURNING alerts_enabled, wake_enabled, agent_answer_minutes, updated_at;
