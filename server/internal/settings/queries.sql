-- name: GetSettings :one
SELECT * FROM settings;

-- name: UpdateSettings :one
UPDATE settings
SET alerts_enabled = coalesce(sqlc.narg('alerts_enabled'), alerts_enabled),
    wake_enabled = coalesce(sqlc.narg('wake_enabled'), wake_enabled),
    agent_answer_minutes = coalesce(sqlc.narg('agent_answer_minutes'), agent_answer_minutes),
    quiet_while_in_use = coalesce(sqlc.narg('quiet_while_in_use'), quiet_while_in_use),
    rings_on_phone_in_use = coalesce(sqlc.narg('rings_on_phone_in_use'), rings_on_phone_in_use),
    agent_history_days = coalesce(sqlc.narg('agent_history_days'), agent_history_days),
    agents_go_on = coalesce(sqlc.narg('agents_go_on'), agents_go_on),
    agents_suggest_messages = coalesce(sqlc.narg('agents_suggest_messages'), agents_suggest_messages),
    morning_at = coalesce(sqlc.narg('morning_at'), morning_at),
    time_zone = coalesce(sqlc.narg('time_zone'), time_zone),
    clipboard_shared = coalesce(sqlc.narg('clipboard_shared'), clipboard_shared),
    clipboard_pictures = coalesce(sqlc.narg('clipboard_pictures'), clipboard_pictures),
    clipboard_pictures_by_themselves = coalesce(sqlc.narg('clipboard_pictures_by_themselves'), clipboard_pictures_by_themselves),
    sum_up_notifications = coalesce(sqlc.narg('sum_up_notifications'), sum_up_notifications),
    agents_read_notifications = coalesce(sqlc.narg('agents_read_notifications'), agents_read_notifications),
    remove_done_worktrees = coalesce(sqlc.narg('remove_done_worktrees'), remove_done_worktrees),
    computers_approve = coalesce(sqlc.narg('computers_approve'), computers_approve),
    agent_policies = jsonb_strip_nulls(agent_policies || coalesce(sqlc.narg('agent_policies')::jsonb, '{}')),
    agent_policy_exceptions = jsonb_strip_nulls(agent_policy_exceptions || coalesce(sqlc.narg('agent_policy_exceptions')::jsonb, '{}')),
    updated_at = now()
RETURNING *;
