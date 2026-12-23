-- name: GetSettings :one
SELECT alerts_enabled, wake_enabled, agent_answer_minutes, quiet_while_in_use, agent_history_days, agents_go_on, updated_at FROM settings;

-- name: UpdateSettings :one
UPDATE settings
SET alerts_enabled = coalesce(sqlc.narg('alerts_enabled'), alerts_enabled),
    wake_enabled = coalesce(sqlc.narg('wake_enabled'), wake_enabled),
    agent_answer_minutes = coalesce(sqlc.narg('agent_answer_minutes'), agent_answer_minutes),
    quiet_while_in_use = coalesce(sqlc.narg('quiet_while_in_use'), quiet_while_in_use),
    agent_history_days = coalesce(sqlc.narg('agent_history_days'), agent_history_days),
    agents_go_on = coalesce(sqlc.narg('agents_go_on'), agents_go_on),
    updated_at = now()
RETURNING alerts_enabled, wake_enabled, agent_answer_minutes, quiet_while_in_use, agent_history_days, agents_go_on, updated_at;
