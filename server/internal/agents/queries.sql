-- name: ListAgentSessions :many
SELECT * FROM agent_sessions
WHERE id < sqlc.arg('before')
    AND (sqlc.arg('state')::text = '' OR state = sqlc.arg('state')::text)
    AND (sqlc.narg('group_id')::uuid IS NULL OR group_id = sqlc.narg('group_id')::uuid)
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListRecentAgentSessions :many
SELECT * FROM agent_sessions
WHERE (sqlc.arg('before')::uuid = 'ffffffff-ffff-ffff-ffff-ffffffffffff' OR (updated_at, id) < (
        SELECT earlier.updated_at, earlier.id FROM agent_sessions AS earlier WHERE earlier.id = sqlc.arg('before')::uuid
    ))
    AND (sqlc.arg('state')::text = '' OR state = sqlc.arg('state')::text)
    AND (sqlc.narg('group_id')::uuid IS NULL OR group_id = sqlc.narg('group_id')::uuid)
ORDER BY updated_at DESC, id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: GetAgentSession :one
SELECT * FROM agent_sessions WHERE id = $1;

-- name: LockAgentSession :one
SELECT * FROM agent_sessions WHERE id = $1 FOR UPDATE;

-- name: ListRunningAgentSessions :many
SELECT id FROM agent_sessions
WHERE node_id = sqlc.arg('node_id')
    AND state IN ('starting', 'working', 'waiting', 'idle')
    AND node_instance <> sqlc.arg('node_instance')
ORDER BY id;

-- name: ListWorkingAgentSessions :many
SELECT * FROM agent_sessions
WHERE state IN ('starting', 'working')
ORDER BY id;

-- name: NoteAgentSilence :exec
UPDATE agent_sessions SET quiet_since = $2, told_quiet = $3, told_away = $4 WHERE id = $1;

-- name: CreateAgentSession :one
INSERT INTO agent_sessions (
    id, group_id, node_id, provider, directory, title, prompt, model, approval_policy, state, created_by, created_at, updated_at
) VALUES (
    sqlc.arg('id'), sqlc.narg('group_id'), sqlc.arg('node_id'), sqlc.arg('provider'), sqlc.arg('directory'), sqlc.arg('title'),
    sqlc.arg('prompt'), sqlc.arg('model'), sqlc.arg('approval_policy'), 'starting', sqlc.arg('created_by'), sqlc.arg('now'), sqlc.arg('now')
)
RETURNING *;

-- name: SaveAgentSession :one
UPDATE agent_sessions
SET state = $2,
    failure = $3,
    resume_token = $4,
    run = $5,
    node_instance = $6,
    node_event = $7,
    last_sequence = $8,
    updated_at = $9,
    ended_at = $10,
    agent_idle = $11,
    unanswered = $12,
    last_tool = $13,
    told_quiet = $14,
    told_away = $15,
    quiet_since = NULL
WHERE id = $1
RETURNING *;

-- name: CreateAgentEvents :copyfrom
INSERT INTO agent_events (session_id, sequence, kind, body, tool, detail, at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListAgentEvents :many
SELECT * FROM agent_events
WHERE session_id = $1 AND sequence > sqlc.arg('after')
ORDER BY sequence
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListAgentApprovals :many
SELECT * FROM agent_approvals
WHERE (sqlc.arg('before')::uuid = 'ffffffff-ffff-ffff-ffff-ffffffffffff' OR (created_at, id) < (
        SELECT earlier.created_at, earlier.id FROM agent_approvals AS earlier WHERE earlier.id = sqlc.arg('before')::uuid
    ))
    AND (sqlc.arg('status')::text = '' OR status = sqlc.arg('status')::text)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: GetAgentApproval :one
SELECT * FROM agent_approvals WHERE id = $1;

-- name: CreateAgentApproval :one
INSERT INTO agent_approvals (id, session_id, tool, summary, created_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: DecideAgentApproval :one
UPDATE agent_approvals
SET status = $2, reason = $3, decided_by = $4, decided_at = $5
WHERE id = $1 AND status = 'pending'
RETURNING *;

-- name: ListPendingAgentApprovals :many
SELECT * FROM agent_approvals
WHERE session_id = $1 AND status = 'pending'
ORDER BY id;

-- name: ListOverdueAgentApprovals :many
SELECT * FROM agent_approvals
WHERE status = 'pending' AND expires_at <= sqlc.arg('now')
ORDER BY id;

-- name: ListForgottenAgentApprovals :many
SELECT * FROM agent_approvals
WHERE status = 'pending'
    AND expires_at > sqlc.arg('expires_after')
    AND ((reminded < 1 AND created_at <= sqlc.arg('asked_before_first')) OR (reminded < 2 AND created_at <= sqlc.arg('asked_before_second')))
ORDER BY id;

-- name: RemindOfAgentApproval :one
UPDATE agent_approvals SET reminded = $2 WHERE id = $1 RETURNING *;
