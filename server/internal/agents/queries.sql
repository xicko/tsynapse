-- name: ListAgentSessions :many
SELECT * FROM agent_sessions
WHERE id < sqlc.arg('before')
    AND archived = sqlc.arg('archived')::boolean
    AND (sqlc.arg('state')::text = '' OR state = sqlc.arg('state')::text)
    AND (sqlc.narg('group_id')::uuid IS NULL OR group_id = sqlc.narg('group_id')::uuid)
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListRecentAgentSessions :many
SELECT * FROM agent_sessions
WHERE (sqlc.arg('before')::uuid = 'ffffffff-ffff-ffff-ffff-ffffffffffff' OR (pinned, updated_at, id) < (
        SELECT earlier.pinned, earlier.updated_at, earlier.id FROM agent_sessions AS earlier WHERE earlier.id = sqlc.arg('before')::uuid
    ))
    AND archived = sqlc.arg('archived')::boolean
    AND (sqlc.arg('state')::text = '' OR state = sqlc.arg('state')::text)
    AND (sqlc.narg('group_id')::uuid IS NULL OR group_id = sqlc.narg('group_id')::uuid)
ORDER BY pinned DESC, updated_at DESC, id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: GetAgentSession :one
SELECT * FROM agent_sessions WHERE id = $1;

-- name: LockAgentSession :one
SELECT * FROM agent_sessions WHERE id = $1 FOR UPDATE;

-- name: ListRunningAgentSessions :many
SELECT id FROM agent_sessions
WHERE node_id = sqlc.arg('node_id')
    AND (state IN ('starting', 'working', 'waiting') OR (state = 'idle' AND (resume_token = '' OR background > 0 OR helpers > 0)))
    AND node_instance <> sqlc.arg('node_instance')
ORDER BY id;

-- name: ListBusyAgentSessions :many
SELECT id FROM agent_sessions
WHERE node_id = $1 AND state IN ('starting', 'working', 'waiting')
ORDER BY id;

-- name: ListWorkingAgentSessions :many
SELECT * FROM agent_sessions
WHERE state IN ('starting', 'working')
ORDER BY id;

-- name: NoteAgentSilence :exec
UPDATE agent_sessions SET quiet_since = $2, told_quiet = $3, told_away = $4 WHERE id = $1;

-- name: CreateAgentSession :one
INSERT INTO agent_sessions (
    id, group_id, node_id, provider, directory, title, prompt, model, approval_policy, state, created_by, created_at, updated_at,
    request_key, position, attachments, effort, begun_model, begun_effort, begun_policy, plan, worktree_from, begun_by
) VALUES (
    sqlc.arg('id'), sqlc.narg('group_id'), sqlc.arg('node_id'), sqlc.arg('provider'), sqlc.arg('directory'), sqlc.arg('title'),
    sqlc.arg('prompt'), sqlc.arg('model'), sqlc.arg('approval_policy'), 'starting', sqlc.arg('created_by'), sqlc.arg('now'), sqlc.arg('now'),
    sqlc.narg('request_key'), sqlc.arg('position'), sqlc.arg('attachments'), sqlc.arg('effort'), sqlc.arg('model'), sqlc.arg('effort'),
    sqlc.arg('approval_policy'), sqlc.arg('plan'), sqlc.arg('worktree_from'), sqlc.arg('begun_by')
)
ON CONFLICT (created_by, request_key, position) WHERE request_key IS NOT NULL DO NOTHING
RETURNING *;

-- name: ListRepeatedAgentSessions :many
SELECT * FROM agent_sessions
WHERE created_by = sqlc.arg('created_by') AND request_key = sqlc.arg('request_key')::text
ORDER BY position;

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
    continues = $16,
    continue_at = $17,
    continue_told = $18,
    background = $19,
    model = $20,
    effort = $21,
    approval_policy = $22,
    room_used = $23,
    room_size = $24,
    plan = $25,
    worktree_directory = $26,
    worktree_branch = $27,
    settings_event = $28,
    running_model = $29,
    running_effort = $30,
    queue_held = $31,
    tasks = $32,
    running_policy = $33,
    without_auto = $34,
    helpers = $35,
    helpers_revision = $36,
    archived = archived AND $2 IN ('idle', 'stopped', 'failed'),
    quiet_since = NULL
WHERE id = $1
RETURNING *;

-- name: ListAgentSessionsThatGoOn :many
SELECT id FROM agent_sessions
WHERE continues <> '' AND state IN ('idle', 'failed')
ORDER BY id;

-- name: NoteAgentContinuation :exec
INSERT INTO agent_continuations (session_id, reason, at) VALUES ($1, $2, $3);

-- name: CountAgentContinuations :one
SELECT count(*) FROM agent_continuations
WHERE session_id = $1 AND reason = $2 AND at > sqlc.arg('after');

-- name: NoteScheduledAgentWork :exec
INSERT INTO agent_continuations (session_id, reason, at, run_id, result) VALUES ($1, 'schedule', $2, sqlc.arg('run_id')::uuid, $3);

-- name: GetScheduledAgentWork :one
SELECT * FROM agent_continuations WHERE run_id = sqlc.arg('run_id')::uuid;

-- name: BeginScheduledAgentWork :execrows
UPDATE agent_continuations SET result = 'working', at = sqlc.arg('at')
WHERE run_id = sqlc.arg('run_id')::uuid AND session_id = sqlc.arg('session_id') AND result = 'waiting';

-- name: EndScheduledAgentWork :exec
UPDATE agent_continuations AS work SET result = sqlc.arg('result')
WHERE work.session_id = sqlc.arg('session_id')
    AND (work.result = 'working' OR (sqlc.arg('is_over')::boolean AND work.result = 'waiting' AND EXISTS (
        SELECT 1 FROM agent_messages AS message WHERE message.id = work.run_id AND message.status = 'delivered'
    )));

-- name: SettleScheduledAgentWork :exec
UPDATE agent_continuations SET result = sqlc.arg('result') WHERE run_id = sqlc.arg('run_id')::uuid AND result IN ('waiting', 'working');

-- name: ListUnlaunchedAgentSessions :many
SELECT id, node_id FROM agent_sessions
WHERE state = 'starting' AND begun_by <> '' AND run = 1 AND node_event = 0 AND node_instance = ''
ORDER BY id;

-- name: ListWritingAgentSessions :many
SELECT * FROM agent_sessions
WHERE node_id = sqlc.arg('node_id')
    AND approval_policy <> 'read_only'
    AND (state IN ('starting', 'working', 'waiting') OR (state = 'idle' AND queue_held = '' AND continues = '' AND EXISTS (
        SELECT 1 FROM agent_messages
        WHERE agent_messages.session_id = agent_sessions.id AND agent_messages.status = 'waiting' AND agent_messages.after_turn
            AND agent_messages.created_at > sqlc.arg('queued_after')
    )))
ORDER BY id;

-- name: OrganizeAgentSession :one
UPDATE agent_sessions SET title = $2, pinned = $3, archived = $4, hands_over = $5 WHERE id = $1 RETURNING *;

-- name: SeeAgentSession :one
UPDATE agent_sessions SET seen_through = LEAST(sqlc.arg('sequence')::bigint, last_sequence)
WHERE id = sqlc.arg('id') AND seen_through < LEAST(sqlc.arg('sequence')::bigint, last_sequence)
RETURNING *;

-- name: TakeAgentSessionFromArchive :exec
UPDATE agent_sessions SET archived = false WHERE id = $1 AND archived;

-- name: NoteRemovedAgentWorktree :exec
UPDATE agent_sessions SET worktree_removed = true WHERE id = $1;

-- name: DeleteAgentSession :exec
DELETE FROM agent_sessions WHERE id = $1;

-- name: ListAgentSessionsWithOldOutput :many
SELECT id FROM agent_sessions
WHERE updated_at < sqlc.arg('changed_before')
    AND NOT pinned
    AND state IN ('idle', 'stopped', 'failed')
    AND (EXISTS (SELECT 1 FROM agent_events WHERE agent_events.session_id = agent_sessions.id)
        OR EXISTS (SELECT 1 FROM agent_approvals WHERE agent_approvals.session_id = agent_sessions.id)
        OR EXISTS (SELECT 1 FROM agent_session_attachments WHERE agent_session_attachments.session_id = agent_sessions.id))
ORDER BY updated_at;

-- name: ListForgottenAgentSessions :many
SELECT id FROM agent_sessions
WHERE updated_at < sqlc.arg('changed_before')
    AND NOT pinned
    AND state IN ('idle', 'stopped', 'failed')
ORDER BY updated_at;

-- name: RemoveAgentEvents :one
WITH removed AS (
    DELETE FROM agent_events
    WHERE agent_events.session_id = sqlc.arg('session_id')
        AND agent_events.sequence IN (
            SELECT oldest.sequence FROM agent_events AS oldest
            WHERE oldest.session_id = sqlc.arg('session_id')
            ORDER BY oldest.sequence
            LIMIT sqlc.arg('row_limit')::bigint
        )
    RETURNING agent_events.sequence
)
SELECT count(*) AS removed, coalesce(max(sequence), 0)::bigint AS last FROM removed;

-- name: NoteRemovedAgentEvents :exec
UPDATE agent_sessions SET removed_through = $2 WHERE id = $1;

-- name: RemoveAgentHelpers :exec
DELETE FROM agent_helpers WHERE session_id = $1;

-- name: CreateAgentHelper :one
INSERT INTO agent_helpers (session_id, parent_id, key, description, kind, task, state, revision, started_at, ended_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: SaveAgentHelper :exec
UPDATE agent_helpers
SET state = $2,
    reason = $3,
    steps = $4,
    newest_action = $5,
    newest_tool = $6,
    newest_about = $7,
    last_sequence = $8,
    removed_through = $9,
    size = $10,
    revision = $11,
    started_at = $12,
    ended_at = $13
WHERE id = $1;

-- name: FindAgentHelper :one
SELECT * FROM agent_helpers WHERE session_id = $1 AND key = $2;

-- name: GetAgentHelper :one
SELECT * FROM agent_helpers WHERE session_id = $1 AND id = $2;

-- name: CountAgentHelpers :one
SELECT count(*) AS total, count(*) FILTER (WHERE state = 'working') AS working FROM agent_helpers WHERE session_id = $1;

-- name: ListWorkingAgentHelpers :many
SELECT * FROM agent_helpers WHERE session_id = $1 AND state = 'working' ORDER BY id;

-- name: ListAgentHelpers :many
SELECT * FROM agent_helpers
WHERE session_id = $1 AND revision > sqlc.arg('after')
ORDER BY revision
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListLargeAgentHelpers :many
WITH kept AS (
    SELECT id, state, sum(size) OVER (ORDER BY coalesce(ended_at, 'infinity') DESC, id DESC) AS total FROM agent_helpers
    WHERE session_id = $1 AND size > 0
)
SELECT id FROM kept WHERE state <> 'working' AND total > sqlc.arg('size_limit')::bigint;

-- name: CreateAgentHelperEvents :copyfrom
INSERT INTO agent_helper_events (helper_id, sequence, kind, body, tool, detail, at, call, action, about, changes, starts)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: ListAgentHelperEvents :many
SELECT * FROM agent_helper_events
WHERE helper_id = $1 AND sequence > sqlc.arg('after')
ORDER BY sequence
LIMIT sqlc.arg('row_limit')::bigint;

-- name: RemoveAgentHelperEvents :exec
DELETE FROM agent_helper_events WHERE helper_id = $1 AND sequence <= sqlc.arg('through');

-- name: ShortenAgentHelper :exec
WITH shortened AS (
    UPDATE agent_helpers SET removed_through = last_sequence - 1, size = 0, revision = sqlc.arg('revision')
    WHERE agent_helpers.id = sqlc.arg('id')
    RETURNING agent_helpers.id, agent_helpers.removed_through
)
DELETE FROM agent_helper_events
USING shortened
WHERE agent_helper_events.helper_id = shortened.id AND agent_helper_events.sequence <= shortened.removed_through;

-- name: RemoveAgentApprovals :exec
DELETE FROM agent_approvals WHERE session_id = $1;

-- name: CreateAgentEvents :copyfrom
INSERT INTO agent_events (session_id, sequence, kind, body, tool, detail, at, call, action, about, changes, attachments, asked, starts)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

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
INSERT INTO agent_approvals (id, session_id, tool, summary, created_at, expires_at, repeatable, kind, questions, helper)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: DecideAgentApproval :one
UPDATE agent_approvals
SET status = $2, reason = $3, decided_by = $4, decided_at = $5, for_session = $6, answers = $7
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

-- name: KeepAgentMessage :one
INSERT INTO agent_messages (id, session_id, request_key, body, digest, created_by, login, tags, created_at, attachments, after_turn)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (created_by, request_key) DO NOTHING
RETURNING *;

-- name: GetAgentMessage :one
SELECT * FROM agent_messages WHERE id = $1;

-- name: GetRepeatedAgentMessage :one
SELECT * FROM agent_messages WHERE created_by = $1 AND request_key = $2;

-- name: ListWaitingAgentMessages :many
SELECT * FROM agent_messages
WHERE session_id = $1 AND status = 'waiting'
ORDER BY id;

-- name: ListQueuedAgentMessages :many
SELECT * FROM agent_messages
WHERE session_id = ANY(sqlc.arg('session_ids')::uuid[]) AND status = 'waiting' AND after_turn
ORDER BY id;

-- name: ListSessionsWithWaitingMessages :many
SELECT agent_messages.session_id, agent_sessions.node_id, bool_or(NOT agent_messages.after_turn AND agent_messages.created_at <= sqlc.arg('too_old'))::boolean AS outlived
FROM agent_messages
JOIN agent_sessions ON agent_sessions.id = agent_messages.session_id
WHERE agent_messages.status = 'waiting'
    AND (NOT agent_messages.after_turn OR (agent_sessions.state = 'idle' AND agent_sessions.queue_held = '' AND agent_sessions.continues = ''))
GROUP BY agent_messages.session_id, agent_sessions.node_id
ORDER BY agent_messages.session_id;

-- name: SettleAgentMessage :execrows
UPDATE agent_messages
SET status = sqlc.arg('status'),
    body = '',
    attachments = CASE WHEN sqlc.arg('status') = 'delivered' THEN attachments ELSE '{}' END
WHERE id = sqlc.arg('id') AND status = 'waiting';

-- name: ForgetAgentMessage :exec
WITH forgotten AS (
    DELETE FROM agent_continuations WHERE run_id = $1
)
DELETE FROM agent_messages WHERE id = $1;

-- name: DropWaitingAgentMessages :exec
UPDATE agent_messages SET status = 'dropped', body = '', attachments = '{}' WHERE session_id = $1 AND status = 'waiting' AND NOT after_turn;

-- name: NoteArrivedAgentMessage :execrows
UPDATE agent_messages SET status = 'delivered', body = ''
WHERE id = $1 AND session_id = $2 AND status = 'waiting' AND after_turn;

-- name: EditAgentMessage :one
UPDATE agent_messages SET body = $2, attachments = $3, revision = revision + 1, edited_until = NULL
WHERE id = $1
RETURNING *;

-- name: HoldAgentMessage :one
UPDATE agent_messages SET edited_until = $2 WHERE id = $1 RETURNING *;

-- name: SendAgentMessageNow :one
UPDATE agent_messages SET after_turn = false, edited_until = NULL, created_at = sqlc.arg('now') WHERE id = $1 RETURNING *;

-- name: QueueAgentMessage :exec
UPDATE agent_messages SET after_turn = true WHERE id = $1 AND status = 'waiting';

-- name: ListUsedAgentFolders :many
SELECT directory, max(created_at)::timestamptz AS used_at FROM agent_sessions
WHERE node_id = $1 AND (state <> 'failed' OR resume_token <> '')
GROUP BY directory
ORDER BY used_at DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListUsedAgentModels :many
SELECT provider, model, max(created_at)::timestamptz AS used_at FROM agent_sessions
WHERE model <> '' AND state <> 'failed'
GROUP BY provider, model
ORDER BY used_at DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: CreateAgentAttachment :one
INSERT INTO agent_attachments (id, name, media_type, size_bytes, sha256, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetAgentAttachment :one
SELECT * FROM agent_attachments WHERE id = $1;

-- name: FindAgentAttachments :many
SELECT * FROM agent_attachments WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: HoldAgentAttachments :many
SELECT id FROM agent_attachments
WHERE id = ANY(sqlc.arg('ids')::uuid[])
ORDER BY id
FOR KEY SHARE;

-- name: LinkAgentAttachments :exec
INSERT INTO agent_session_attachments (session_id, attachment_id, created_at)
SELECT sqlc.arg('session_id')::uuid, held.id, sqlc.arg('now')::timestamptz
FROM agent_attachments AS held
WHERE held.id = ANY(sqlc.arg('ids')::uuid[])
ON CONFLICT DO NOTHING;

-- name: FindLinkedAgentAttachments :many
SELECT attachment_id FROM agent_session_attachments
WHERE session_id = sqlc.arg('session_id') AND attachment_id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ListLinkedAgentAttachments :many
SELECT attachment_id FROM agent_session_attachments
WHERE session_id = $1
ORDER BY attachment_id;

-- name: UnlinkAgentAttachments :many
DELETE FROM agent_session_attachments AS link
WHERE link.session_id = $1
    AND NOT EXISTS (
        SELECT 1 FROM agent_messages AS message
        WHERE message.session_id = link.session_id AND message.status = 'waiting' AND link.attachment_id = ANY(message.attachments)
    )
RETURNING link.attachment_id;

-- name: UnlinkUnusedAgentAttachments :execrows
DELETE FROM agent_session_attachments AS link
WHERE link.created_at < sqlc.arg('linked_before')
    AND NOT EXISTS (
        SELECT 1 FROM agent_sessions AS session
        WHERE session.id = link.session_id AND link.attachment_id = ANY(session.attachments)
    )
    AND NOT EXISTS (
        SELECT 1 FROM agent_messages AS message
        WHERE message.session_id = link.session_id AND link.attachment_id = ANY(message.attachments)
    )
    AND NOT EXISTS (
        SELECT 1 FROM agent_events AS event
        WHERE event.session_id = link.session_id AND event.attachments <> '{}' AND link.attachment_id = ANY(event.attachments)
    );

-- name: ListLooseAgentAttachments :many
SELECT loose.id FROM agent_attachments AS loose
WHERE loose.created_at < sqlc.arg('created_before')
    AND NOT EXISTS (SELECT 1 FROM agent_session_attachments AS link WHERE link.attachment_id = loose.id)
ORDER BY loose.id;

-- name: LockAgentAttachments :exec
SELECT id FROM agent_attachments
WHERE id = ANY(sqlc.arg('ids')::uuid[])
ORDER BY id
FOR UPDATE;

-- name: RemoveLooseAgentAttachments :many
DELETE FROM agent_attachments
WHERE id = ANY(sqlc.arg('ids')::uuid[])
    AND NOT EXISTS (SELECT 1 FROM agent_session_attachments WHERE agent_session_attachments.attachment_id = agent_attachments.id)
RETURNING id;

-- name: ListSessionsWithAttachments :many
SELECT DISTINCT link.session_id
FROM agent_session_attachments AS link
JOIN agent_sessions AS session ON session.id = link.session_id
WHERE session.node_id = sqlc.arg('node_id') AND link.session_id = ANY(sqlc.arg('session_ids')::uuid[]);

-- name: ListExistingAgentSessions :many
SELECT id FROM agent_sessions WHERE node_id = sqlc.arg('node_id') AND id = ANY(sqlc.arg('session_ids')::uuid[]);

-- name: ListAgentAttachmentIDs :many
SELECT id FROM agent_attachments WHERE id > sqlc.arg('after') ORDER BY id LIMIT sqlc.arg('row_limit')::bigint;

-- name: KnownAgentAttachmentIDs :many
SELECT id FROM agent_attachments WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: UnlinkLostAgentAttachment :exec
DELETE FROM agent_session_attachments WHERE attachment_id = $1;

-- name: FindAgentSessions :many
SELECT
    sqlc.embed(agent_sessions),
    coalesce(hit.sequence, 0)::bigint AS hit_sequence,
    coalesce(hit.kind, '')::text AS hit_kind,
    coalesce(hit.body, '')::text AS hit_body
FROM agent_sessions
CROSS JOIN LATERAL (
    SELECT coalesce(array_agg(wanted.pattern), '{}')::text[] AS patterns
    FROM (
        SELECT lower(normalize(given, NFC) COLLATE "pg_c_utf8") AS pattern FROM unnest(sqlc.arg('patterns')::text[]) AS given
    ) AS wanted
    WHERE lower(normalize(concat_ws(E'\n',
            agent_sessions.title,
            agent_sessions.directory,
            agent_sessions.worktree_branch,
            (sqlc.arg('computers')::text[])[array_position(sqlc.arg('node_ids')::text[], agent_sessions.node_id)]
        ), NFC) COLLATE "pg_c_utf8") NOT LIKE wanted.pattern
) AS missing
LEFT JOIN LATERAL (
    SELECT either.sequence, either.kind, either.body FROM (
        (
            SELECT agent_events.sequence, agent_events.kind, agent_events.body FROM agent_events
            WHERE agent_events.session_id = agent_sessions.id
                AND agent_events.kind IN ('prompt', 'message')
                AND lower(agent_events.body COLLATE "pg_c_utf8") LIKE ALL (missing.patterns)
            ORDER BY agent_events.sequence DESC
            LIMIT 1
        )
        UNION ALL
        SELECT 0, 'prompt', agent_sessions.prompt
        WHERE lower(agent_sessions.prompt COLLATE "pg_c_utf8") LIKE ALL (missing.patterns)
    ) AS either
    ORDER BY either.sequence DESC
    LIMIT 1
) AS hit ON cardinality(missing.patterns) > 0
WHERE (cardinality(missing.patterns) = 0 OR hit.sequence IS NOT NULL)
    AND (sqlc.arg('before')::uuid = 'ffffffff-ffff-ffff-ffff-ffffffffffff' OR (agent_sessions.updated_at, agent_sessions.id) < (
        SELECT earlier.updated_at, earlier.id FROM agent_sessions AS earlier WHERE earlier.id = sqlc.arg('before')::uuid
    ))
ORDER BY agent_sessions.updated_at DESC, agent_sessions.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListAgentHandOverRules :many
SELECT * FROM agent_hand_over_rules ORDER BY provider;

-- name: SaveAgentHandOverRule :one
INSERT INTO agent_hand_over_rules (provider, target, enabled, model, effort, approval_policy)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (provider) DO UPDATE
SET target = excluded.target, enabled = excluded.enabled, model = excluded.model, effort = excluded.effort, approval_policy = excluded.approval_policy
RETURNING *;

-- name: ListLimitedAgentSessions :many
SELECT * FROM agent_sessions
WHERE continues = 'limit'
    AND state IN ('idle', 'working')
    AND resume_token <> ''
    AND continue_at > sqlc.arg('resets_after')::timestamptz
    AND handed_for IS DISTINCT FROM continue_at
ORDER BY id;

-- name: HasLimitedAgentSession :one
SELECT EXISTS (
    SELECT 1 FROM agent_sessions
    WHERE node_id = $1 AND provider = $2 AND continues = 'limit' AND continue_at > sqlc.arg('now')::timestamptz
);

-- name: CountAgentHandOvers :one
SELECT count(*) FROM agent_continuations
JOIN agent_sessions ON agent_sessions.id = agent_continuations.session_id
WHERE agent_sessions.chain_id = $1 AND agent_continuations.reason = 'hand_over' AND agent_continuations.at > sqlc.arg('after');

-- name: LinkAgentHeir :one
UPDATE agent_sessions SET handed_from = sqlc.arg('handed_from')::uuid, chain_id = sqlc.arg('chain_id')::uuid WHERE id = $1 RETURNING *;

-- name: NoteAgentHandOver :exec
UPDATE agent_sessions SET handed_for = sqlc.arg('handed_for')::timestamptz, chain_id = sqlc.arg('chain_id')::uuid WHERE id = $1;

-- name: NoteAgentHeirAtWork :exec
INSERT INTO agent_continuations (session_id, reason, at, result) VALUES ($1, 'hand_over', $2, 'working');

-- name: ListAgentChains :many
SELECT * FROM agent_sessions
WHERE chain_id = ANY(sqlc.arg('chain_ids')::uuid[])
ORDER BY updated_at DESC, id DESC;

-- name: FindLastPromptedAgentSession :one
SELECT agent_sessions.id FROM agent_sessions
JOIN LATERAL (
    SELECT agent_events.at FROM agent_events
    WHERE agent_events.session_id = agent_sessions.id AND agent_events.kind = 'prompt'
    ORDER BY agent_events.sequence DESC
    LIMIT 1
) AS prompted ON true
WHERE agent_sessions.chain_id = $1
ORDER BY prompted.at DESC, agent_sessions.id DESC
LIMIT 1;

-- name: ListAgentWords :many
SELECT kind, body, detail FROM agent_events
WHERE session_id = $1 AND kind IN ('prompt', 'message')
ORDER BY sequence DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: BeginAgentMorning :execrows
INSERT INTO agent_morning (told_on) VALUES ($1)
ON CONFLICT (only_row) DO UPDATE SET told_on = excluded.told_on WHERE agent_morning.told_on < excluded.told_on;

-- name: ListAgentSessionsThatRanByThemselves :many
SELECT * FROM agent_sessions
WHERE updated_at >= sqlc.arg('since') AND (
    EXISTS (
        SELECT 1 FROM agent_continuations
        WHERE agent_continuations.session_id = agent_sessions.id
            AND agent_continuations.at >= sqlc.arg('since')
            AND agent_continuations.result NOT IN ('waiting', 'dropped')
    )
    OR continues = '' AND EXISTS (
        SELECT 1 FROM agent_events
        WHERE agent_events.session_id = agent_sessions.id
            AND agent_events.at >= sqlc.arg('since')
            AND agent_events.kind = 'state'
            AND agent_events.body = 'working'
            AND agent_events.detail = sqlc.arg('limit_note')
    )
)
ORDER BY updated_at DESC, id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListAgentSkillsOff :many
SELECT skill FROM agent_skills_off WHERE node_id = $1 ORDER BY skill LIMIT sqlc.arg('row_limit')::bigint;

-- name: TurnAgentSkillsOff :exec
INSERT INTO agent_skills_off (node_id, skill)
SELECT sqlc.arg('node_id'), unnest(sqlc.arg('skills')::text[])
ON CONFLICT DO NOTHING;

-- name: TurnAgentSkillsOn :exec
DELETE FROM agent_skills_off WHERE node_id = sqlc.arg('node_id') AND skill = ANY(sqlc.arg('skills')::text[]);

-- name: GetLastAgentRoom :one
SELECT room_size FROM agent_sessions
WHERE provider = sqlc.arg('provider') AND room_size > 0
ORDER BY node_id = sqlc.arg('node_id') DESC, updated_at DESC
LIMIT 1;
