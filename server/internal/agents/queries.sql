-- name: ListAgentSessions :many
SELECT * FROM agent_sessions
WHERE id < sqlc.arg('before')
    AND opinion_of IS NULL
    AND archived = sqlc.arg('archived')::boolean
    AND (sqlc.arg('state')::text = '' OR state = sqlc.arg('state')::text OR (sqlc.arg('state')::text = 'at_work' AND state IN ('starting', 'working', 'waiting')))
    AND (sqlc.narg('group_id')::uuid IS NULL OR group_id = sqlc.narg('group_id')::uuid)
    AND (sqlc.narg('project_id')::uuid IS NULL OR project_id = sqlc.narg('project_id')::uuid)
    AND (is_question OR NOT sqlc.arg('only_questions')::boolean)
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListRecentAgentSessions :many
SELECT * FROM agent_sessions
WHERE (sqlc.arg('before')::uuid = 'ffffffff-ffff-ffff-ffff-ffffffffffff' OR (pinned, updated_at, id) < (
        SELECT earlier.pinned, earlier.updated_at, earlier.id FROM agent_sessions AS earlier WHERE earlier.id = sqlc.arg('before')::uuid
    ))
    AND opinion_of IS NULL
    AND archived = sqlc.arg('archived')::boolean
    AND (sqlc.arg('state')::text = '' OR state = sqlc.arg('state')::text OR (sqlc.arg('state')::text = 'at_work' AND state IN ('starting', 'working', 'waiting')))
    AND (sqlc.narg('group_id')::uuid IS NULL OR group_id = sqlc.narg('group_id')::uuid)
    AND (sqlc.narg('project_id')::uuid IS NULL OR project_id = sqlc.narg('project_id')::uuid)
    AND (is_question OR NOT sqlc.arg('only_questions')::boolean)
ORDER BY pinned DESC, updated_at DESC, id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: GetAgentSession :one
SELECT * FROM agent_sessions WHERE id = $1;

-- name: LockAgentSession :one
SELECT * FROM agent_sessions WHERE id = $1 FOR UPDATE;

-- name: ListRunningAgentSessions :many
SELECT id FROM agent_sessions
WHERE node_id = sqlc.arg('node_id')
    AND (state IN ('starting', 'working', 'waiting') OR (state = 'idle' AND (resume_token = '' OR background > 0 OR helpers > 0 OR without_checks_since IS NOT NULL)))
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

-- name: ListAgentSessionsAtWork :many
SELECT * FROM agent_sessions
WHERE state IN ('starting', 'working', 'waiting') AND NOT is_question AND opinion_of IS NULL
ORDER BY created_at, id;

-- name: ListNodesWhereWorkersFail :many
SELECT DISTINCT node_id FROM agent_sessions
WHERE is_worker AND state = 'failed' AND ended_at > sqlc.arg('since')::timestamptz AND ended_at < created_at + interval '1 minute';

-- name: ListAgentSessionsToStop :many
SELECT id FROM agent_sessions
WHERE state IN ('starting', 'working', 'waiting') OR continues <> '' OR (loops IS NOT NULL AND state <> 'stopped') OR (state = 'idle' AND (background > 0 OR helpers > 0 OR EXISTS (
        SELECT 1 FROM agent_messages WHERE agent_messages.session_id = agent_sessions.id AND agent_messages.status = 'waiting'
    ) OR EXISTS (
        SELECT 1 FROM agent_crew_notes WHERE agent_crew_notes.worker_id = agent_sessions.id AND agent_crew_notes.kind = 'queued'
    )))
ORDER BY EXISTS (SELECT 1 FROM agent_projects WHERE agent_projects.manager_id = agent_sessions.id) DESC, id;

-- name: NoteAgentSilence :exec
UPDATE agent_sessions SET quiet_since = $2, told_quiet = $3, told_away = $4 WHERE id = $1;

-- name: CreateAgentSession :one
INSERT INTO agent_sessions (
    id, group_id, node_id, provider, directory, title, prompt, model, approval_policy, state, created_by, created_at, updated_at,
    request_key, position, attachments, effort, begun_model, begun_effort, begun_policy, plan, worktree_from, begun_by,
    project_id, project_chosen, is_worker, forked_from, forked_at, is_question, asked_login, asked_tags, opinion_of, opinion_at, opinion_on, opinion_changes,
    conversation_from, title_by, was_worker
) VALUES (
    sqlc.arg('id'), sqlc.narg('group_id'), sqlc.arg('node_id'), sqlc.arg('provider'), sqlc.arg('directory'), sqlc.arg('title'),
    sqlc.arg('prompt'), sqlc.arg('model'), sqlc.arg('approval_policy'), 'starting', sqlc.arg('created_by'), sqlc.arg('now'), sqlc.arg('now'),
    sqlc.narg('request_key'), sqlc.arg('position'), sqlc.arg('attachments'), sqlc.arg('effort'), sqlc.arg('model'), sqlc.arg('effort'),
    sqlc.arg('approval_policy'), sqlc.arg('plan'), sqlc.arg('worktree_from'), sqlc.arg('begun_by'),
    sqlc.narg('project_id'), sqlc.arg('project_chosen'), sqlc.arg('is_worker'), sqlc.narg('forked_from'), sqlc.arg('forked_at'),
    sqlc.arg('is_question'), sqlc.arg('asked_login'), sqlc.arg('asked_tags'),
    sqlc.narg('opinion_of'), sqlc.arg('opinion_at'), sqlc.narg('opinion_on'), sqlc.arg('opinion_changes'),
    sqlc.arg('conversation_from'), sqlc.arg('title_by'), sqlc.arg('was_worker')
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
    directory = $37,
    suggested_message = $38,
    without_checks_since = $39,
    checks_event = $40,
    rewound = $41,
    loops = $42,
    goal = $43,
    stopped_loops = $44,
    is_overloaded = $45,
    overloaded_model = $46,
    switched_from = $47,
    suggested_title = $48,
    archived = archived AND $2 IN ('idle', 'stopped', 'failed'),
    quiet_since = NULL
WHERE id = $1
RETURNING *;

-- name: ListAgentSessionsThatGoOn :many
SELECT id FROM agent_sessions
WHERE continues <> '' AND state IN ('idle', 'failed')
ORDER BY id;

-- name: ListRestingAgentSessionsWithLoops :many
SELECT id FROM agent_sessions
WHERE loops IS NOT NULL AND state IN ('idle', 'failed')
ORDER BY id;

-- name: ListAgentSessionsWithUntoldStops :many
SELECT id FROM agent_sessions
WHERE stopped_loops @> '[{"told": false}]' AND state NOT IN ('stopped', 'failed')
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

-- name: ListAgentSessionsInFolders :many
SELECT * FROM agent_sessions
WHERE node_id = sqlc.arg('node_id')
    AND NOT is_question
    AND (state IN ('starting', 'working', 'waiting') OR (state = 'idle' AND queue_held = '' AND continues = '' AND EXISTS (
        SELECT 1 FROM agent_messages
        WHERE agent_messages.session_id = agent_sessions.id AND agent_messages.status = 'waiting' AND agent_messages.after_turn
            AND agent_messages.created_at > sqlc.arg('queued_after')
    )))
ORDER BY id;

-- name: OrganizeAgentSession :one
UPDATE agent_sessions SET title = $2, pinned = $3, archived = $4, hands_over = $5, title_by = $6 WHERE id = $1 RETURNING *;

-- name: RetitleAgentWorker :execrows
UPDATE agent_sessions SET title = $2, title_by = $3
WHERE id = $1 AND is_worker AND title_by <> 'person' AND (title, title_by) <> ($2, $3);

-- name: SeeAgentSession :one
UPDATE agent_sessions SET seen_through = LEAST(sqlc.arg('sequence')::bigint, last_sequence)
WHERE id = sqlc.arg('id') AND seen_through < LEAST(sqlc.arg('sequence')::bigint, last_sequence)
RETURNING *;

-- name: ForgetSuggestedAgentMessages :many
UPDATE agent_sessions SET suggested_message = '' WHERE suggested_message <> '' RETURNING id;

-- name: TakeAgentSessionFromArchive :exec
UPDATE agent_sessions SET archived = false WHERE id = $1 AND archived;

-- name: ArchiveOldAgentQuestions :many
UPDATE agent_sessions SET archived = true
WHERE is_question AND NOT archived AND NOT pinned AND updated_at < sqlc.arg('changed_before')
    AND state IN ('idle', 'stopped', 'failed') AND continues = ''
    AND NOT EXISTS (SELECT 1 FROM agent_messages WHERE agent_messages.session_id = agent_sessions.id AND agent_messages.status = 'waiting')
RETURNING id;

-- name: NoteRemovedAgentWorktree :exec
UPDATE agent_sessions SET worktree_removed = true WHERE id = $1;

-- name: NoteAgentWorktreesIn :many
UPDATE agent_sessions SET worktree_removed = sqlc.arg('removed')
WHERE node_id = sqlc.arg('node_id') AND worktree_directory <> '' AND worktree_removed <> sqlc.arg('removed')
    AND starts_with(worktree_directory || '/', sqlc.arg('folder')::text || '/')
RETURNING id;

-- name: DeleteAgentSession :exec
DELETE FROM agent_sessions WHERE id = $1 OR opinion_of = $1;

-- name: ListAgentSessionsWithOldOutput :many
SELECT agent_sessions.id FROM agent_sessions
WHERE agent_sessions.updated_at < sqlc.arg('changed_before')
    AND NOT agent_sessions.pinned
    AND NOT EXISTS (SELECT 1 FROM agent_sessions AS judged WHERE judged.id = agent_sessions.opinion_of AND judged.pinned)
    AND agent_sessions.state IN ('idle', 'stopped', 'failed')
    AND (EXISTS (SELECT 1 FROM agent_events WHERE agent_events.session_id = agent_sessions.id)
        OR EXISTS (SELECT 1 FROM agent_approvals WHERE agent_approvals.session_id = agent_sessions.id)
        OR EXISTS (SELECT 1 FROM agent_artifacts WHERE agent_artifacts.session_id = agent_sessions.id AND agent_artifacts.starred_at IS NULL)
        OR EXISTS (
            SELECT 1 FROM agent_session_attachments AS link
            WHERE link.session_id = agent_sessions.id AND NOT EXISTS (
                SELECT 1 FROM agent_artifacts AS artifact
                WHERE artifact.session_id = link.session_id AND artifact.content_id = link.attachment_id AND artifact.starred_at IS NOT NULL
            )
        ))
ORDER BY agent_sessions.updated_at;

-- name: ListAgentSessionsWithOldEvents :many
SELECT agent_sessions.id FROM agent_sessions
WHERE NOT agent_sessions.pinned
    AND NOT EXISTS (SELECT 1 FROM agent_sessions AS judged WHERE judged.id = agent_sessions.opinion_of AND judged.pinned)
    AND (
        SELECT oldest.at FROM agent_events AS oldest
        WHERE oldest.session_id = agent_sessions.id
        ORDER BY oldest.sequence
        LIMIT 1
    ) < sqlc.arg('before')::timestamptz
ORDER BY agent_sessions.id;

-- name: ListAgentSessionsWithLongOutputs :many
SELECT agent_sessions.id FROM agent_sessions
WHERE NOT agent_sessions.pinned
    AND NOT EXISTS (SELECT 1 FROM agent_sessions AS judged WHERE judged.id = agent_sessions.opinion_of AND judged.pinned)
    AND (
        SELECT next.at FROM agent_events AS next
        WHERE next.session_id = agent_sessions.id AND next.sequence > agent_sessions.shortened_through
        ORDER BY next.sequence
        LIMIT 1
    ) < sqlc.arg('before')::timestamptz
ORDER BY agent_sessions.id;

-- name: ShortenAgentOutputs :one
WITH reached AS (
    SELECT event.sequence FROM agent_events AS event
    JOIN agent_sessions AS session ON session.id = event.session_id
    WHERE event.session_id = sqlc.arg('session_id')
        AND NOT session.pinned
        AND event.sequence > session.shortened_through
        AND event.sequence < coalesce((
            SELECT min(younger.sequence) FROM agent_events AS younger
            WHERE younger.session_id = sqlc.arg('session_id') AND younger.at >= sqlc.arg('before')::timestamptz
        ), 9223372036854775807)
    ORDER BY event.sequence
    LIMIT sqlc.arg('row_limit')::bigint
), shortened AS (
    UPDATE agent_events
    SET body = left(agent_events.body, sqlc.arg('each_end')::integer) || E'\n…\n' || right(agent_events.body, sqlc.arg('each_end')::integer),
        left_out = length(agent_events.body) - 2 * sqlc.arg('each_end')::integer
    FROM reached
    WHERE agent_events.session_id = sqlc.arg('session_id') AND agent_events.sequence = reached.sequence
        AND agent_events.kind = 'result' AND length(agent_events.body) > sqlc.arg('longest')::integer
), noted AS (
    UPDATE agent_sessions SET shortened_through = greatest(shortened_through, (SELECT max(reached.sequence) FROM reached))
    WHERE id = sqlc.arg('session_id')
)
SELECT count(*) FROM reached;

-- name: ListForgottenAgentSessions :many
SELECT agent_sessions.id FROM agent_sessions
WHERE agent_sessions.updated_at < sqlc.arg('changed_before')
    AND NOT agent_sessions.pinned
    AND NOT EXISTS (SELECT 1 FROM agent_sessions AS judged WHERE judged.id = agent_sessions.opinion_of AND judged.pinned)
    AND NOT EXISTS (SELECT 1 FROM agent_artifacts WHERE agent_artifacts.session_id = agent_sessions.id AND agent_artifacts.starred_at IS NOT NULL)
    AND agent_sessions.state IN ('idle', 'stopped', 'failed')
ORDER BY agent_sessions.updated_at;

-- name: RemoveAgentEvents :one
WITH removed AS (
    DELETE FROM agent_events
    WHERE agent_events.session_id = sqlc.arg('session_id')
        AND agent_events.sequence IN (
            SELECT oldest.sequence FROM agent_events AS oldest
            WHERE oldest.session_id = sqlc.arg('session_id')
                AND oldest.sequence < coalesce((
                    SELECT min(younger.sequence) FROM agent_events AS younger
                    WHERE younger.session_id = sqlc.arg('session_id') AND younger.at >= sqlc.arg('before')::timestamptz
                ), 9223372036854775807)
            ORDER BY oldest.sequence
            LIMIT sqlc.arg('row_limit')::bigint
        )
    RETURNING agent_events.sequence
)
SELECT count(*) AS removed, coalesce(max(sequence), 0)::bigint AS last FROM removed;

-- name: NoteRemovedAgentEvents :exec
UPDATE agent_sessions SET removed_through = $2 WHERE id = $1;

-- name: RemoveAgentHelpers :exec
DELETE FROM agent_helpers WHERE session_id = $1 AND coalesce(ended_at, started_at) < sqlc.arg('before')::timestamptz;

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

-- name: ShortenAgentHelperStep :one
WITH step AS (
    SELECT began.helper_id, began.sequence, began.detail FROM agent_helper_events AS began
    WHERE began.helper_id = $1 AND began.kind = 'tool' AND began.call = $2
    ORDER BY began.sequence DESC
    LIMIT 1
), shortened AS (
    UPDATE agent_helper_events SET detail = split_part(step.detail, E'\n', 1)
    FROM step
    WHERE agent_helper_events.helper_id = step.helper_id AND agent_helper_events.sequence = step.sequence
    RETURNING octet_length(step.detail) - octet_length(agent_helper_events.detail) AS saved
)
SELECT coalesce(sum(saved), 0)::bigint AS saved FROM shortened;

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
DELETE FROM agent_approvals WHERE session_id = $1 AND created_at < sqlc.arg('before')::timestamptz;

-- name: CreateAgentEvents :copyfrom
INSERT INTO agent_events (session_id, sequence, kind, body, tool, detail, at, call, action, about, changes, attachments, asked, starts, conversation, place, begins)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17);

-- name: ShortenAgentStep :exec
UPDATE agent_events SET detail = split_part(detail, E'\n', 1)
WHERE agent_events.session_id = $1 AND agent_events.sequence = (
    SELECT step.sequence FROM agent_events AS step
    WHERE step.session_id = $1 AND step.sequence > sqlc.arg('after') AND step.kind = 'tool' AND step.call = $2
    ORDER BY step.sequence DESC
    LIMIT 1
);

-- name: NewestAgentAnswer :one
SELECT coalesce(max(sequence), 0)::bigint FROM agent_events WHERE session_id = $1 AND kind = 'message'
    AND NOT (SELECT rewound FROM agent_sessions WHERE id = $1) @> sequence;

-- name: ListAgentEvents :many
SELECT * FROM agent_events
WHERE session_id = $1 AND sequence > sqlc.arg('after')
ORDER BY sequence
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListWrittenAgentEvents :many
SELECT * FROM agent_events
WHERE session_id = $1 AND sequence > sqlc.arg('after') AND (kind <> 'state' OR asked IS NOT NULL)
    AND NOT (SELECT rewound FROM agent_sessions WHERE id = $1) @> sequence
ORDER BY sequence
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListDecidedAgentPlans :many
SELECT summary, decided_at::timestamptz AS decided_at FROM agent_approvals
WHERE session_id = $1 AND kind = 'plan' AND decided_at IS NOT NULL;

-- name: RestedAgentSince :one
SELECT EXISTS (
    SELECT 1 FROM agent_events
    WHERE session_id = $1 AND sequence > sqlc.arg('after') AND kind = 'state' AND body = 'idle'
);

-- name: ListAgentApprovals :many
SELECT * FROM agent_approvals
WHERE (sqlc.arg('before')::uuid = 'ffffffff-ffff-ffff-ffff-ffffffffffff' OR (created_at, id) < (
        SELECT earlier.created_at, earlier.id FROM agent_approvals AS earlier WHERE earlier.id = sqlc.arg('before')::uuid
    ))
    AND (sqlc.arg('status')::text = '' OR status = sqlc.arg('status')::text)
    AND (sqlc.narg('project_id')::uuid IS NULL OR session_id IN (
        SELECT session.id FROM agent_sessions AS session WHERE session.project_id = sqlc.narg('project_id')::uuid
    ))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: GetAgentApproval :one
SELECT * FROM agent_approvals WHERE id = $1;

-- name: CreateAgentApproval :one
INSERT INTO agent_approvals (id, session_id, tool, summary, created_at, expires_at, repeatable, kind, questions, helper, command, dangers, worker)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: DecideAgentApproval :one
UPDATE agent_approvals
SET status = $2, reason = $3, decided_by = $4, decided_at = $5, for_session = $6, answers = $7, rule_id = $8,
    kept_answer = CASE WHEN $4 = '' THEN kept_answer END
WHERE id = $1 AND status = 'pending'
RETURNING *;

-- name: KeepAgentAnswer :one
UPDATE agent_approvals SET kept_answer = $2
WHERE id = $1 AND status = 'pending'
RETURNING *;

-- name: UseAgentApprovalRule :one
UPDATE agent_approval_rules SET used_at = sqlc.arg('now')::timestamptz, uses = uses + 1
WHERE key = sqlc.arg('key') AND policy = ANY(sqlc.arg('policies')::text[]) AND made_at > sqlc.arg('made_after') AND off_since IS NULL
RETURNING *;

-- name: CountAgentApprovalRules :one
SELECT count(*) FROM agent_approval_rules WHERE project_id IS NULL;

-- name: KeepAgentApprovalRule :one
INSERT INTO agent_approval_rules (id, key, node_id, line, repository, main, folder, policy, made_by, made_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (key) DO UPDATE SET policy = excluded.policy, made_by = excluded.made_by, made_at = excluded.made_at, off_since = NULL
RETURNING id;

-- name: ListAgentApprovalRules :many
SELECT * FROM agent_approval_rules
WHERE project_id IS NULL AND made_at > sqlc.arg('made_after')
ORDER BY made_at DESC, id;

-- name: GetAgentApprovalRule :one
SELECT * FROM agent_approval_rules WHERE id = $1;

-- name: TurnOnAgentApprovalRule :one
UPDATE agent_approval_rules SET off_since = NULL WHERE id = $1 RETURNING *;

-- name: RemoveAgentApprovalRule :one
DELETE FROM agent_approval_rules WHERE id = $1 RETURNING *;

-- name: RemoveAgentApprovalRulesOfNode :exec
DELETE FROM agent_approval_rules WHERE node_id = $1;

-- name: ForgetAgentApprovalRules :exec
DELETE FROM agent_approval_rules WHERE project_id IS NULL AND made_at <= sqlc.arg('made_before');

-- name: ListNodesForAgentWorkers :many
SELECT node_id FROM agent_approval_rules WHERE project_id = sqlc.arg('project_id')::uuid AND off_since IS NULL;

-- name: UseAgentWorkerRule :one
UPDATE agent_approval_rules SET used_at = sqlc.arg('now')::timestamptz, uses = uses + 1
WHERE project_id = sqlc.arg('project_id')::uuid AND node_id = sqlc.arg('node_id') AND off_since IS NULL
RETURNING id;

-- name: KeepAgentWorkerRule :one
INSERT INTO agent_approval_rules (id, key, node_id, project_id, line, repository, main, folder, policy, made_by, made_at)
VALUES ($1, $2, $3, sqlc.arg('project_id')::uuid, '', '', '', '', '', $4, $5)
ON CONFLICT (key) DO UPDATE SET made_by = excluded.made_by, made_at = excluded.made_at, off_since = NULL
RETURNING id;

-- name: ListAgentWorkerRules :many
SELECT sqlc.embed(rule), sqlc.embed(project)
FROM agent_approval_rules AS rule
JOIN agent_projects AS project ON project.id = rule.project_id
ORDER BY rule.made_at DESC, rule.id;

-- name: ListLastAgentWorkerAsks :many
SELECT DISTINCT ON (approval.worker ->> 'nodeId') approval.*
FROM agent_approvals AS approval
WHERE approval.worker ->> 'projectId' = sqlc.arg('project_id')::text
ORDER BY approval.worker ->> 'nodeId', approval.created_at DESC, approval.id DESC;

-- name: CreateAgentWorkerStart :exec
INSERT INTO agent_worker_starts (id, approval_id, provider, wanted, created_at) VALUES ($1, $2, $3, $4, $5);

-- name: ListWaitingAgentWorkerStarts :many
SELECT sqlc.embed(start), sqlc.embed(approval)
FROM agent_worker_starts AS start
JOIN agent_approvals AS approval ON approval.id = start.approval_id
JOIN agent_sessions AS session ON session.id = approval.session_id
WHERE start.settled_at IS NULL AND session.project_id = sqlc.arg('project_id')::uuid
ORDER BY start.id;

-- name: ListAnsweredAgentWorkerStarts :many
SELECT sqlc.embed(start), sqlc.embed(approval)
FROM agent_worker_starts AS start
JOIN agent_approvals AS approval ON approval.id = start.approval_id
WHERE start.settled_at IS NULL AND approval.status <> 'pending'
ORDER BY start.id;

-- name: SettleAgentWorkerStart :exec
UPDATE agent_worker_starts
SET wanted = '{}', outcome = sqlc.arg('outcome'), settled_at = sqlc.arg('at')::timestamptz,
    told_at = CASE WHEN sqlc.arg('outcome') = '' THEN sqlc.arg('at')::timestamptz END
WHERE id = sqlc.arg('id') AND settled_at IS NULL;

-- name: DropAgentWorkerStarts :exec
UPDATE agent_worker_starts SET wanted = '{}', settled_at = sqlc.arg('at')::timestamptz, told_at = sqlc.arg('at')::timestamptz
WHERE settled_at IS NULL AND (sqlc.narg('session_id')::uuid IS NULL OR approval_id IN (
    SELECT approval.id FROM agent_approvals AS approval WHERE approval.session_id = sqlc.narg('session_id')::uuid
));

-- name: ListUntoldAgentWorkerStarts :many
SELECT start.id, start.outcome
FROM agent_worker_starts AS start
JOIN agent_approvals AS approval ON approval.id = start.approval_id
JOIN agent_sessions AS session ON session.id = approval.session_id
WHERE start.settled_at IS NOT NULL AND start.told_at IS NULL AND session.project_id = sqlc.arg('project_id')::uuid
ORDER BY start.id
LIMIT sqlc.arg('row_limit')::bigint;

-- name: NoteToldAgentWorkerStarts :exec
UPDATE agent_worker_starts SET told_at = sqlc.arg('at')::timestamptz, outcome = '' WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ListSessionsWithAgentWorkerAsks :many
SELECT DISTINCT session_id FROM agent_approvals WHERE status = 'pending' AND worker IS NOT NULL;

-- name: ListPendingAgentApprovals :many
SELECT * FROM agent_approvals
WHERE session_id = $1 AND status = 'pending'
ORDER BY id;

-- name: ListOpenAgentApprovals :many
SELECT * FROM agent_approvals
WHERE status = 'pending' AND kept_answer IS NULL AND expires_at > sqlc.arg('now')
ORDER BY created_at, id;

-- name: ListOverdueAgentApprovals :many
SELECT * FROM agent_approvals
WHERE status = 'pending' AND expires_at <= sqlc.arg('now')
ORDER BY id;

-- name: ListForgottenAgentApprovals :many
SELECT * FROM agent_approvals
WHERE status = 'pending' AND kept_answer IS NULL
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
WITH reopened AS (
    UPDATE agent_todos SET status = 'open', answer = '', message_id = NULL, settled_at = NULL, revision = agent_todos.revision + 1
    WHERE agent_todos.message_id = sqlc.arg('id') AND sqlc.arg('status') = 'dropped'
        AND EXISTS (SELECT 1 FROM agent_messages AS message WHERE message.id = agent_todos.message_id AND message.status = 'waiting')
)
UPDATE agent_messages
SET status = sqlc.arg('status'),
    body = '',
    attachments = CASE WHEN sqlc.arg('status') = 'delivered' THEN agent_messages.attachments ELSE '{}' END
WHERE agent_messages.id = sqlc.arg('id') AND agent_messages.status = 'waiting';

-- name: ForgetAgentMessage :exec
WITH forgotten AS (
    DELETE FROM agent_continuations WHERE run_id = $1
), reopened AS (
    UPDATE agent_todos SET status = 'open', answer = '', message_id = NULL, settled_at = NULL, revision = agent_todos.revision + 1
    WHERE agent_todos.message_id = $1
)
DELETE FROM agent_messages WHERE agent_messages.id = $1;

-- name: DropWaitingAgentMessages :exec
WITH reopened AS (
    UPDATE agent_todos SET status = 'open', answer = '', message_id = NULL, settled_at = NULL, revision = agent_todos.revision + 1
    WHERE agent_todos.message_id IN (
        SELECT message.id FROM agent_messages AS message
        WHERE message.session_id = $1 AND message.status = 'waiting' AND NOT message.after_turn
    )
)
UPDATE agent_messages SET status = 'dropped', body = '', attachments = '{}'
WHERE agent_messages.session_id = $1 AND agent_messages.status = 'waiting' AND NOT agent_messages.after_turn;

-- name: NoteAgentAsker :exec
UPDATE agent_sessions SET asked_login = $2, asked_tags = $3 WHERE id = $1;

-- name: NoteArrivedAgentMessage :execrows
WITH asked AS (
    UPDATE agent_sessions SET asked_login = message.login, asked_tags = message.tags
    FROM agent_messages AS message
    WHERE message.id = $1 AND message.session_id = $2 AND message.status = 'waiting' AND agent_sessions.id = message.session_id
)
UPDATE agent_messages SET status = 'delivered', body = ''
WHERE agent_messages.id = $1 AND agent_messages.session_id = $2 AND agent_messages.status = 'waiting';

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
WHERE node_id = $1 AND NOT is_question AND opinion_of IS NULL AND (state <> 'failed' OR resume_token <> '')
GROUP BY directory
ORDER BY used_at DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListAgentWorkplaces :many
SELECT DISTINCT ON (folder) coalesce(nullif(worktree_directory, ''), directory)::text AS folder, id FROM agent_sessions
WHERE node_id = $1 AND NOT archived AND NOT is_question AND NOT worktree_removed
ORDER BY folder, updated_at DESC, id;

-- name: ListOpenAgentFolders :many
SELECT DISTINCT coalesce(nullif(worktree_directory, ''), directory)::text AS folder FROM agent_sessions
WHERE node_id = sqlc.arg('node_id') AND id <> sqlc.arg('except') AND NOT archived AND NOT is_question AND NOT worktree_removed
    AND approval_policy <> sqlc.arg('reads_only');

-- name: ListLastAgentSessionsInFolders :many
SELECT DISTINCT ON (folder) coalesce(nullif(worktree_directory, ''), directory)::text AS folder, id FROM agent_sessions
WHERE node_id = sqlc.arg('node_id') AND NOT is_question AND NOT archived
    AND coalesce(nullif(worktree_directory, ''), directory) = ANY (sqlc.arg('folders')::text[])
ORDER BY folder, updated_at DESC, id DESC;

-- name: ListAgentConversationsInUse :many
SELECT wanted.conversation::text AS conversation
FROM unnest(sqlc.arg('conversations')::text[]) AS wanted (conversation)
WHERE EXISTS (
    SELECT 1 FROM agent_sessions AS session
    WHERE session.node_id = sqlc.arg('node_id') AND NOT session.archived AND (
        session.resume_token = wanted.conversation
        OR EXISTS (SELECT 1 FROM agent_helpers AS helper WHERE helper.session_id = session.id AND helper.key = wanted.conversation)
        OR EXISTS (SELECT 1 FROM agent_tokens AS counted WHERE counted.session_id = session.id AND counted.conversation = wanted.conversation)
    )
);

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
    AND link.created_at < sqlc.arg('before')::timestamptz
    AND NOT EXISTS (
        SELECT 1 FROM agent_events AS event
        WHERE event.session_id = link.session_id AND event.attachments <> '{}' AND link.attachment_id = ANY(event.attachments)
    )
    AND NOT EXISTS (
        SELECT 1 FROM agent_messages AS message
        WHERE message.session_id = link.session_id AND message.status = 'waiting' AND link.attachment_id = ANY(message.attachments)
    )
    AND NOT EXISTS (
        SELECT 1 FROM agent_artifacts AS artifact
        WHERE artifact.session_id = link.session_id AND artifact.content_id = link.attachment_id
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
    )
    AND NOT EXISTS (
        SELECT 1 FROM agent_pages AS page
        WHERE page.session_id = link.session_id AND page.id = link.attachment_id
    )
    AND NOT EXISTS (
        SELECT 1 FROM agent_artifacts AS artifact
        WHERE artifact.session_id = link.session_id AND artifact.content_id = link.attachment_id AND artifact.starred_at IS NOT NULL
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

-- name: IsAddressInAnswer :one
SELECT (count(*) > 0)::boolean AS is_named
FROM (
    SELECT event.body FROM agent_events AS event
    WHERE event.session_id = sqlc.arg('session_id') AND event.kind = 'message'
    UNION ALL
    SELECT helped.body FROM agent_helper_events AS helped
    JOIN agent_helpers AS helper ON helper.id = helped.helper_id
    WHERE helper.session_id = sqlc.arg('session_id') AND helped.kind = 'message'
) AS answer
WHERE strpos(answer.body, sqlc.arg('address')) > 0 OR strpos(answer.body, sqlc.arg('unescaped')) > 0;

-- name: GetAgentPage :one
SELECT sqlc.embed(page), sqlc.embed(content)
FROM agent_pages AS page
JOIN agent_attachments AS content ON content.id = page.id
WHERE page.id = $1;

-- name: FindAgentPage :one
SELECT sqlc.embed(page), sqlc.embed(content)
FROM agent_pages AS page
JOIN agent_attachments AS content ON content.id = page.id
WHERE page.session_id = $1 AND page.address = $2;

-- name: SumAgentPages :one
SELECT coalesce(sum(content.size_bytes), 0)::bigint AS size_bytes
FROM agent_pages AS page
JOIN agent_attachments AS content ON content.id = page.id
WHERE page.session_id = $1;

-- name: MeasureShownPictures :one
SELECT
    count(*) FILTER (WHERE event.sequence > (
        SELECT coalesce(max(prompt.sequence), 0) FROM agent_events AS prompt
        WHERE prompt.session_id = $1 AND prompt.kind = 'prompt'
    )) AS this_turn,
    coalesce(sum(content.size_bytes), 0)::bigint AS size_bytes
FROM agent_events AS event
JOIN agent_attachments AS content ON content.id = ANY(event.attachments)
WHERE event.session_id = $1 AND event.kind = 'picture' AND event.attachments <> '{}';

-- name: CreateAgentPage :one
INSERT INTO agent_pages (id, session_id, title, address, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: RemoveAgentPageAt :many
DELETE FROM agent_pages WHERE session_id = $1 AND address = $2
RETURNING id;

-- name: NameAgentAttachment :one
UPDATE agent_attachments SET name = $2, media_type = $3
WHERE id = $1
RETURNING *;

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
            SELECT agent_events.sequence, CASE WHEN agent_events.detail IN ('manager', 'crew') THEN 'message' ELSE agent_events.kind END AS kind, agent_events.body
            FROM agent_events
            WHERE agent_events.session_id = agent_sessions.id
                AND agent_events.kind IN ('prompt', 'message')
                AND (sqlc.narg('since')::timestamptz IS NULL OR agent_events.at >= sqlc.narg('since')::timestamptz)
                AND (sqlc.narg('until')::timestamptz IS NULL OR agent_events.at <= sqlc.narg('until')::timestamptz)
                AND lower(agent_events.body COLLATE "pg_c_utf8") LIKE ALL (missing.patterns)
            ORDER BY agent_events.sequence DESC
            LIMIT 1
        )
        UNION ALL
        SELECT 0, CASE agent_sessions.begun_by WHEN 'manager' THEN 'message' ELSE 'prompt' END, agent_sessions.prompt
        WHERE lower(agent_sessions.prompt COLLATE "pg_c_utf8") LIKE ALL (missing.patterns)
            AND (sqlc.narg('since')::timestamptz IS NULL OR agent_sessions.created_at >= sqlc.narg('since')::timestamptz)
    ) AS either
    ORDER BY either.sequence DESC
    LIMIT 1
) AS hit ON cardinality(missing.patterns) > 0
WHERE (cardinality(missing.patterns) = 0 OR hit.sequence IS NOT NULL)
    AND agent_sessions.opinion_of IS NULL
    AND (sqlc.narg('project_id')::uuid IS NULL OR agent_sessions.project_id = sqlc.narg('project_id')::uuid)
    AND (sqlc.arg('provider')::text = '' OR agent_sessions.provider = sqlc.arg('provider')::text)
    AND (sqlc.arg('node_id')::text = '' OR agent_sessions.node_id = sqlc.arg('node_id')::text)
    AND (sqlc.narg('since')::timestamptz IS NULL OR agent_sessions.updated_at >= sqlc.narg('since')::timestamptz)
    AND (sqlc.narg('until')::timestamptz IS NULL OR agent_sessions.created_at <= sqlc.narg('until')::timestamptz)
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
WHERE session_id = $1 AND sequence < sqlc.arg('before') AND kind IN ('prompt', 'message')
    AND NOT (SELECT rewound FROM agent_sessions WHERE id = $1) @> sequence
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

-- name: ListAgentMCPServersOff :many
SELECT name FROM agent_mcp_servers_off
WHERE node_id = $1 AND provider = $2
ORDER BY name LIMIT sqlc.arg('row_limit')::bigint;

-- name: TurnAgentMCPServersOff :exec
INSERT INTO agent_mcp_servers_off (node_id, provider, name)
SELECT sqlc.arg('node_id'), sqlc.arg('provider'), unnest(sqlc.arg('names')::text[])
ON CONFLICT DO NOTHING;

-- name: TurnAgentMCPServersOn :exec
DELETE FROM agent_mcp_servers_off
WHERE node_id = sqlc.arg('node_id') AND provider = sqlc.arg('provider') AND name = ANY(sqlc.arg('names')::text[]);

-- name: MayChangeGitHub :one
SELECT EXISTS (SELECT 1 FROM agent_github_changes WHERE node_id = $1);

-- name: AllowGitHubChanges :exec
INSERT INTO agent_github_changes (node_id, allowed_at) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: ForbidGitHubChanges :exec
DELETE FROM agent_github_changes WHERE node_id = $1;

-- name: MergeAgentPullWhenReady :exec
INSERT INTO agent_pull_merges (project_id, number, title, node_id, directory, head, base, method, login, device_id, turned_on_by, checks, turned_on_at, look_at, seen_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, sqlc.arg('now'), sqlc.arg('now'), sqlc.arg('now'))
ON CONFLICT (project_id, number) DO UPDATE
SET title = excluded.title, node_id = excluded.node_id, directory = excluded.directory, head = excluded.head, base = excluded.base, method = excluded.method, checks = excluded.checks, fewer_since = NULL,
    login = excluded.login, device_id = excluded.device_id, turned_on_by = excluded.turned_on_by, turned_on_at = excluded.turned_on_at, look_at = excluded.look_at, seen_at = excluded.seen_at, refusals = 0, kept_by_github = 0;

-- name: GetAgentPullMerge :one
SELECT * FROM agent_pull_merges WHERE project_id = $1 AND number = $2;

-- name: ListAgentPullMerges :many
SELECT * FROM agent_pull_merges ORDER BY look_at;

-- name: PlanAgentPullMerge :exec
UPDATE agent_pull_merges
SET look_at = $3, at_github = $4, told_github = told_github OR $4, refusals = $5, seen_at = $6, checks = $7, fewer_since = $8
WHERE project_id = $1 AND number = $2;

-- name: NoteAgentPullToldGitHub :exec
UPDATE agent_pull_merges SET told_github = $3, kept_by_github = 0 WHERE project_id = $1 AND number = $2;

-- name: CountAgentPullKeptByGitHub :one
UPDATE agent_pull_merges SET kept_by_github = kept_by_github + 1 WHERE project_id = $1 AND number = $2 RETURNING kept_by_github;

-- name: LookAtAgentPullMergesOf :exec
UPDATE agent_pull_merges SET look_at = sqlc.arg('now') WHERE node_id = sqlc.arg('node_id');

-- name: EndAgentPullMerge :exec
DELETE FROM agent_pull_merges WHERE project_id = $1 AND number = $2;

-- name: RepairAgentPullByItself :exec
INSERT INTO agent_pull_repairs (project_id, number, title, node_id, directory, provider, model, effort, approval_policy, login, device_id, turned_on_by, turned_on_at, look_at, seen_at, read_through)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, sqlc.arg('now'), sqlc.arg('now'), sqlc.arg('now'), sqlc.arg('now'))
ON CONFLICT (project_id, number) DO UPDATE
SET title = excluded.title, node_id = excluded.node_id, directory = excluded.directory, provider = excluded.provider, model = excluded.model, effort = excluded.effort, approval_policy = excluded.approval_policy,
    login = excluded.login, device_id = excluded.device_id, turned_on_by = excluded.turned_on_by, turned_on_at = excluded.turned_on_at, look_at = excluded.look_at, seen_at = excluded.seen_at,
    repairs = 0, repaired_head = '', answered_head = '';

-- name: GetAgentPullRepair :one
SELECT * FROM agent_pull_repairs WHERE project_id = $1 AND number = $2;

-- name: ListAgentPullRepairs :many
SELECT * FROM agent_pull_repairs ORDER BY look_at;

-- name: SaveAgentPullRepair :exec
UPDATE agent_pull_repairs
SET look_at = $3, seen_at = $4, read_through = $5, repairs = $6, repaired_head = $7, session_id = $8, run_id = $9, run_text = $10, run_from = $11, run_begun = $12, answered_head = $13
WHERE project_id = $1 AND number = $2;

-- name: LookAtAgentPullRepair :exec
UPDATE agent_pull_repairs SET look_at = sqlc.arg('now') WHERE project_id = sqlc.arg('project_id') AND number = sqlc.arg('number');

-- name: EndAgentPullRepair :exec
DELETE FROM agent_pull_repairs WHERE project_id = $1 AND number = $2;

-- name: GetLastAgentRoom :one
SELECT room_size FROM agent_sessions
WHERE provider = sqlc.arg('provider') AND room_size > 0
ORDER BY node_id = sqlc.arg('node_id') DESC, updated_at DESC
LIMIT 1;

-- name: LockAgentProjects :exec
SELECT pg_advisory_xact_lock(hashtext('agent_projects'));

-- name: CreateAgentProject :one
INSERT INTO agent_projects (id, kind, name, repository, created_at) VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetAgentProject :one
SELECT * FROM agent_projects WHERE id = $1;

-- name: GetAgentProjectInUse :one
SELECT COALESCE(NULLIF(project.title, ''), project.name)::text AS name FROM agent_projects AS project
WHERE project.id = $1 AND EXISTS (
    SELECT 1 FROM agent_sessions AS session WHERE session.project_id = project.id AND NOT session.archived AND session.opinion_of IS NULL
);

-- name: SaveAgentProject :exec
UPDATE agent_projects SET kind = $2, name = $3, title = $4, repository = $5, hidden = $6, manager_id = $7, manager_chosen = $8 WHERE id = $1;

-- name: DeleteAgentProject :exec
DELETE FROM agent_projects WHERE id = $1;

-- name: FindAgentProjectKeys :many
SELECT * FROM agent_project_keys WHERE key = ANY(sqlc.arg('keys')::text[]);

-- name: KeepAgentProjectKey :exec
INSERT INTO agent_project_keys (key, project_id) VALUES ($1, $2)
ON CONFLICT (key) DO UPDATE SET project_id = excluded.project_id;

-- name: ListProjectsOfAgentSessions :many
SELECT id, project_id::uuid AS project_id FROM agent_sessions
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND project_id IS NOT NULL;

-- name: CountAgentProjectKeys :one
SELECT count(*) FROM agent_project_keys WHERE project_id = $1;

-- name: MoveAgentProjectKeys :exec
UPDATE agent_project_keys SET project_id = sqlc.arg('into') WHERE project_id = sqlc.arg('from');

-- name: GetAgentProjectFolder :one
SELECT * FROM agent_project_folders WHERE node_id = $1 AND directory = $2;

-- name: KeepAgentProjectFolder :exec
INSERT INTO agent_project_folders (node_id, directory, kind, project_id, main, apart, told_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (node_id, directory) DO UPDATE
SET kind = excluded.kind, project_id = excluded.project_id, main = excluded.main, apart = excluded.apart, told_at = excluded.told_at;

-- name: NoteToldAgentProjectFolder :exec
UPDATE agent_project_folders SET told_at = sqlc.arg('told_at')::timestamptz WHERE node_id = $1 AND directory = $2;

-- name: MoveAgentProjectFolders :exec
UPDATE agent_project_folders SET project_id = sqlc.arg('into')::uuid WHERE project_id = sqlc.arg('from')::uuid;

-- name: ListAgentFoldersWithoutProject :many
SELECT DISTINCT node_id, directory FROM agent_sessions WHERE project_id IS NULL AND NOT is_question ORDER BY node_id, directory;

-- name: BeginAgentProjectFolder :exec
UPDATE agent_project_folders SET new_since = sqlc.arg('new_since')::timestamptz WHERE node_id = $1 AND directory = $2;

-- name: LoseNewAgentFolder :many
UPDATE agent_project_folders SET new_since = NULL
WHERE node_id = $1 AND directory = $2 AND new_since IS NOT NULL
RETURNING project_id;

-- name: SettleNewAgentFolders :exec
UPDATE agent_project_folders AS folder SET new_since = NULL
WHERE folder.new_since IS NOT NULL AND EXISTS (
    SELECT 1 FROM agent_sessions AS session
    WHERE session.project_id = folder.project_id AND (session.archived OR session.state NOT IN ('starting', 'failed') OR session.resume_token <> '')
);

-- name: ListNewAgentFolders :many
SELECT folder.node_id, folder.directory, folder.new_since::timestamptz AS new_since
FROM agent_project_folders AS folder
JOIN agent_projects AS project ON project.id = folder.project_id AND NOT project.hidden
WHERE folder.new_since IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM agent_sessions AS session
    WHERE session.project_id = folder.project_id AND (session.archived OR session.state <> 'failed' OR session.resume_token <> '')
)
ORDER BY folder.new_since DESC, folder.node_id, folder.directory
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListAgentFoldersToAskFor :many
SELECT asked.directory FROM (
    SELECT session.directory, session.updated_at FROM agent_sessions AS session
    LEFT JOIN agent_project_folders AS folder ON folder.node_id = session.node_id AND folder.directory = session.directory
    WHERE session.node_id = sqlc.arg('node_id') AND NOT session.is_question AND (folder.told_at IS NULL OR folder.told_at < sqlc.arg('told_before')::timestamptz)
    UNION ALL
    SELECT folder.directory, folder.new_since FROM agent_project_folders AS folder
    WHERE folder.node_id = sqlc.arg('node_id') AND folder.new_since IS NOT NULL
) AS asked
GROUP BY asked.directory
ORDER BY max(asked.updated_at) DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: PlaceAgentSessions :exec
UPDATE agent_sessions SET project_id = sqlc.arg('project_id')::uuid
WHERE node_id = sqlc.arg('node_id') AND directory = sqlc.arg('directory') AND NOT project_chosen
    AND project_id IS DISTINCT FROM sqlc.arg('project_id')::uuid;

-- name: ListAgentSessionsToSetApart :many
SELECT session.id FROM agent_sessions AS session
LEFT JOIN agent_projects AS project ON project.id = session.project_id
WHERE session.node_id = $1 AND session.directory = $2 AND NOT session.project_chosen AND project.kind IS DISTINCT FROM 'session'
ORDER BY session.id;

-- name: PlaceAgentSession :exec
UPDATE agent_sessions SET project_id = sqlc.arg('project_id')::uuid, project_chosen = $2, is_worker = $3,
    was_worker = (was_worker OR is_worker) AND NOT sqlc.arg('may_lead')::boolean
WHERE id = $1;

-- name: LetGoOfAgentSession :exec
UPDATE agent_sessions SET project_chosen = false, is_worker = false, was_worker = (was_worker OR is_worker) AND NOT sqlc.arg('may_lead')::boolean
WHERE id = $1;

-- name: MoveAgentSessions :exec
UPDATE agent_sessions SET project_id = sqlc.arg('into')::uuid, project_chosen = project_chosen OR sqlc.arg('chosen')::boolean
WHERE project_id = sqlc.arg('from')::uuid;

-- name: ShowAgentProject :exec
UPDATE agent_projects SET hidden = false WHERE id = $1 AND hidden;

-- name: ChooseAgentManager :exec
UPDATE agent_projects SET manager_id = sqlc.arg('manager')::uuid, manager_chosen = true WHERE id = $1;

-- name: SucceedAgentManager :exec
UPDATE agent_projects AS project SET manager_id = sqlc.arg('next')::uuid, manager_chosen = false
WHERE project.id = $1 AND NOT EXISTS (
    SELECT 1 FROM agent_sessions AS manager
    WHERE manager.id = project.manager_id AND NOT manager.archived
        AND (manager.state NOT IN ('stopped', 'failed') OR manager.continues <> '')
        AND (project.manager_chosen OR manager.begun_by NOT IN ('schedule', 'repair'))
);

-- name: FollowAgentChains :many
UPDATE agent_projects AS project SET manager_id = member.id
FROM agent_sessions AS manager
JOIN agent_sessions AS member ON member.chain_id = manager.chain_id AND member.id <> manager.id
WHERE manager.id = project.manager_id AND manager.state IN ('idle', 'stopped', 'failed')
    AND member.state IN ('starting', 'working', 'waiting') AND member.project_id = project.id AND NOT member.archived AND NOT member.is_worker
RETURNING project.id;

-- name: ElectAgentManagers :many
WITH vacant AS (
    SELECT project.id, project.kind FROM agent_projects AS project
    WHERE NOT EXISTS (
        SELECT 1 FROM agent_sessions AS manager
        WHERE manager.id = project.manager_id AND manager.project_id = project.id AND NOT manager.archived AND NOT manager.is_worker
    )
), best AS (
    SELECT DISTINCT ON (session.project_id) session.project_id, session.id
    FROM agent_sessions AS session
    JOIN vacant ON vacant.id = session.project_id
    LEFT JOIN agent_project_folders AS folder ON folder.node_id = session.node_id AND folder.directory = session.directory
    WHERE NOT session.archived AND NOT session.is_worker AND session.opinion_of IS NULL AND (NOT session.was_worker OR vacant.kind = 'session')
    ORDER BY session.project_id,
        session.begun_by NOT IN ('schedule', 'repair') DESC,
        session.forked_from IS NULL DESC,
        (session.state NOT IN ('stopped', 'failed') OR session.continues <> '') DESC,
        session.pinned DESC,
        (session.worktree_from = '' AND folder.apart IS NOT TRUE) DESC,
        session.updated_at DESC,
        session.id DESC
)
UPDATE agent_projects AS project SET manager_id = best.id, manager_chosen = false
FROM vacant
LEFT JOIN best ON best.project_id = vacant.id
WHERE project.id = vacant.id AND project.manager_id IS DISTINCT FROM best.id
RETURNING project.id;

-- name: RemoveEmptyAgentProjects :exec
DELETE FROM agent_projects AS project
WHERE (project.kind = 'session' OR project.title = '' AND NOT project.hidden)
    AND NOT EXISTS (SELECT 1 FROM agent_sessions AS session WHERE session.project_id = project.id);

-- name: ListAgentProjects :many
WITH listed AS (
    SELECT project.id, max(session.updated_at)::timestamptz AS changed_at, bool_or(session.pinned)::boolean AS pinned
    FROM agent_projects AS project
    JOIN agent_sessions AS session ON session.project_id = project.id AND NOT session.archived AND session.opinion_of IS NULL
    WHERE project.hidden = sqlc.arg('hidden')::boolean
    GROUP BY project.id
)
SELECT sqlc.embed(agent_projects), listed.changed_at
FROM listed
JOIN agent_projects ON agent_projects.id = listed.id
WHERE sqlc.arg('before')::uuid = 'ffffffff-ffff-ffff-ffff-ffffffffffff' OR (listed.pinned, listed.changed_at, listed.id) < (
    SELECT earlier.pinned, earlier.changed_at, earlier.id FROM listed AS earlier WHERE earlier.id = sqlc.arg('before')::uuid
)
ORDER BY listed.pinned DESC, listed.changed_at DESC, listed.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListPinnedAgentProjects :many
SELECT DISTINCT project_id::uuid AS project_id FROM agent_sessions
WHERE project_id = ANY(sqlc.arg('ids')::uuid[]) AND pinned AND NOT archived;

-- name: UnpinAgentProject :exec
UPDATE agent_sessions SET pinned = false WHERE project_id = sqlc.arg('project_id')::uuid AND pinned;

-- name: FindAgentProjects :many
SELECT * FROM agent_projects WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ListNamedAgentSessions :many
SELECT * FROM agent_sessions WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: CountAgentProjectSessions :many
SELECT
    session.project_id::uuid AS project_id,
    session.node_id,
    count(*) AS agents,
    count(*) FILTER (WHERE session.state IN ('starting', 'working', 'waiting') OR session.continues <> '') AS at_work,
    count(*) FILTER (WHERE session.is_worker) AS workers,
    count(*) FILTER (WHERE session.is_worker AND (session.state IN ('starting', 'working', 'waiting') OR session.continues <> '')) AS workers_at_work,
    count(*) FILTER (WHERE NOT session.is_worker AND session.id IS DISTINCT FROM project.manager_id) AS others,
    count(*) FILTER (WHERE NOT session.is_worker AND session.id IS DISTINCT FROM project.manager_id AND (session.state IN ('starting', 'working', 'waiting') OR session.continues <> '')) AS others_at_work,
    count(*) FILTER (
        WHERE NOT session.is_worker AND session.id IS DISTINCT FROM project.manager_id AND session.seen_through > 0
            AND session.last_sequence > session.seen_through AND session.state IN ('idle', 'stopped', 'failed') AND session.continues = ''
    ) AS others_unseen,
    max(session.updated_at)::timestamptz AS changed_at
FROM agent_sessions AS session
JOIN agent_projects AS project ON project.id = session.project_id
WHERE session.project_id = ANY(sqlc.arg('ids')::uuid[]) AND NOT session.archived AND session.opinion_of IS NULL
GROUP BY session.project_id, session.node_id
ORDER BY session.project_id, session.node_id;

-- name: ListAgentProjectFolders :many
SELECT DISTINCT session.project_id::uuid AS project_id, session.node_id,
    (CASE WHEN folder.project_id = session.project_id AND folder.main <> '' THEN folder.main ELSE session.directory END)::text AS main
FROM agent_sessions AS session
LEFT JOIN agent_project_folders AS folder ON folder.node_id = session.node_id AND folder.directory = session.directory
WHERE session.project_id = ANY(sqlc.arg('ids')::uuid[]) AND NOT session.archived AND session.opinion_of IS NULL
ORDER BY 1, 2, 3;

-- name: ListAgentManagers :many
SELECT manager_id::uuid AS manager_id FROM agent_projects WHERE manager_id = ANY(sqlc.arg('ids')::uuid[]);

-- name: CountWaitingAgentProjects :many
SELECT session.project_id::uuid AS project_id, count(*) AS waiting
FROM agent_approvals AS approval
JOIN agent_sessions AS session ON session.id = approval.session_id
WHERE approval.status = 'pending' AND approval.kept_answer IS NULL AND session.project_id = ANY(sqlc.arg('ids')::uuid[])
GROUP BY session.project_id;

-- name: ListLastAgentMessages :many
SELECT session.id, said.body
FROM agent_sessions AS session
JOIN LATERAL (
    SELECT left(agent_events.body, 2000)::text AS body FROM agent_events
    WHERE agent_events.session_id = session.id AND agent_events.kind = 'message' AND NOT session.rewound @> agent_events.sequence
    ORDER BY agent_events.sequence DESC
    LIMIT 1
) AS said ON true
WHERE session.id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ListAgentWorkers :many
SELECT * FROM agent_sessions
WHERE project_id = sqlc.arg('project_id')::uuid AND is_worker AND NOT archived
ORDER BY id;

-- name: ListAgentProjectPlaces :many
SELECT folder.node_id, folder.main, folder.kind
FROM agent_project_folders AS folder
LEFT JOIN agent_sessions AS session ON session.node_id = folder.node_id AND session.directory = folder.directory
WHERE folder.project_id = sqlc.arg('project_id')::uuid AND folder.main <> ''
GROUP BY folder.node_id, folder.main, folder.kind
ORDER BY folder.kind = 'repository' DESC, max(session.updated_at) DESC NULLS LAST, folder.main;

-- name: CountAgentCrew :one
WITH since AS (
    SELECT GREATEST(
        sqlc.arg('earliest')::timestamptz,
        CASE WHEN manager.begun_by = '' THEN manager.created_at END,
        (
            SELECT max(message.created_at) FROM agent_messages AS message
            WHERE message.session_id = manager.id
                AND NOT EXISTS (SELECT 1 FROM agent_continuations AS work WHERE work.run_id = message.id)
        )
    )::timestamptz AS moment
    FROM agent_sessions AS manager WHERE manager.id = sqlc.arg('manager_id')
), counted AS (
    SELECT
        count(*) FILTER (WHERE worker.begun_by = 'manager' AND worker.created_at >= since.moment AND worker.id <> sqlc.arg('starting')::uuid) AS starts,
        count(*) FILTER (WHERE worker.is_worker AND (worker.state IN ('starting', 'working', 'waiting') OR worker.continues <> '' OR queue.is_there)) AS at_work,
        count(*) FILTER (WHERE worker.is_worker AND (worker.state IN ('starting', 'working') OR queue.is_there)) AS busy
    FROM since, agent_sessions AS worker
    CROSS JOIN LATERAL (SELECT EXISTS (SELECT 1 FROM agent_crew_notes AS note WHERE note.worker_id = worker.id AND note.kind = 'queued' AND note.told_at IS NULL) AS is_there) AS queue
    WHERE worker.project_id = sqlc.arg('project_id')::uuid
)
SELECT
    since.moment::timestamptz AS since,
    counted.starts,
    counted.at_work,
    counted.busy,
    (
        SELECT count(*) FROM agent_crew_notes AS note
        JOIN agent_sessions AS worker ON worker.id = note.worker_id
        WHERE worker.project_id = sqlc.arg('project_id')::uuid AND note.kind IN ('message', 'sent', 'queued', 'undelivered') AND note.at >= since.moment
    ) AS messages
FROM since, counted;

-- name: AddAgentCrewNote :exec
INSERT INTO agent_crew_notes (id, worker_id, kind, body, at, told_at) VALUES ($1, $2, $3, $4, $5, $6);

-- name: OvertakeAgentCrewNotes :exec
UPDATE agent_crew_notes SET told_at = sqlc.arg('at')::timestamptz, body = ''
WHERE worker_id = sqlc.arg('worker_id') AND told_at IS NULL AND kind NOT IN ('message', 'queued', 'undelivered');

-- name: ListAgentCrewNews :many
SELECT sqlc.embed(note), sqlc.embed(worker)
FROM agent_crew_notes AS note
JOIN agent_sessions AS worker ON worker.id = note.worker_id
WHERE worker.project_id = sqlc.arg('project_id')::uuid AND worker.is_worker AND note.told_at IS NULL AND note.kind <> 'queued'
ORDER BY note.id
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListQueuedAgentCrewNotes :many
SELECT * FROM agent_crew_notes WHERE worker_id = $1 AND kind = 'queued' AND told_at IS NULL ORDER BY id;

-- name: ListAgentCrewQueues :many
SELECT worker.id, worker.node_id
FROM agent_crew_notes AS note
JOIN agent_sessions AS worker ON worker.id = note.worker_id
WHERE note.kind = 'queued' AND note.told_at IS NULL
GROUP BY worker.id, worker.node_id
ORDER BY min(note.id::text);

-- name: SettleQueuedAgentCrewNote :exec
UPDATE agent_crew_notes SET kind = sqlc.arg('kind'), body = sqlc.arg('body'), told_at = sqlc.narg('told_at')
WHERE id = sqlc.arg('id') AND kind = 'queued';

-- name: DropQueuedAgentCrewNotes :execrows
UPDATE agent_crew_notes SET kind = 'sent', body = '', told_at = sqlc.arg('at')::timestamptz
WHERE worker_id = sqlc.arg('worker_id') AND kind = 'queued';

-- name: DropAllQueuedAgentCrewNotes :exec
UPDATE agent_crew_notes SET kind = 'sent', body = '', told_at = sqlc.arg('at')::timestamptz WHERE kind = 'queued' AND told_at IS NULL;

-- name: NoteToldAgentCrewNews :exec
UPDATE agent_crew_notes SET told_at = sqlc.arg('at')::timestamptz, body = '' WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: RemoveAgentCrewNotes :exec
DELETE FROM agent_crew_notes WHERE worker_id = $1 AND at < sqlc.arg('before')::timestamptz;

-- name: GetLastAgentCrewNote :one
SELECT kind FROM agent_crew_notes
WHERE worker_id = $1 AND kind NOT IN ('message', 'sent', 'queued', 'undelivered', 'begun')
ORDER BY at DESC, id DESC
LIMIT 1;

-- name: ListAgentManagersWithNews :many
SELECT manager.id, manager.node_id
FROM agent_projects AS project
JOIN agent_sessions AS manager ON manager.id = project.manager_id
WHERE project.id IN (
        SELECT worker.project_id
        FROM agent_crew_notes AS note
        JOIN agent_sessions AS worker ON worker.id = note.worker_id
        WHERE note.told_at IS NULL AND note.kind <> 'queued' AND worker.is_worker
        UNION
        SELECT session.project_id
        FROM agent_worker_starts AS start
        JOIN agent_approvals AS approval ON approval.id = start.approval_id
        JOIN agent_sessions AS session ON session.id = approval.session_id
        WHERE start.settled_at IS NOT NULL AND start.told_at IS NULL
    )
    AND manager.state = 'idle' AND manager.queue_held = '' AND manager.continues = '' AND manager.approval_policy <> 'read_only'
ORDER BY manager.id;

-- name: ListAgentCrewRoles :many
SELECT sqlc.embed(session), project.kind AS project_kind, (project.manager_id IS NOT NULL AND project.manager_id = session.id)::boolean AS leads, (project.manager_id IS NOT NULL)::boolean AS is_led
FROM agent_sessions AS session
JOIN agent_projects AS project ON project.id = session.project_id
WHERE session.node_instance <> '' AND (session.state IN ('starting', 'working', 'waiting') OR session.state = 'idle' AND (session.background > 0 OR session.updated_at > sqlc.arg('since')))
ORDER BY session.id;

-- name: WasAgentPromptedByCrew :one
SELECT EXISTS (
    SELECT 1 FROM (
        SELECT detail FROM agent_events
        WHERE session_id = $1 AND kind = 'prompt'
            AND NOT (SELECT rewound FROM agent_sessions WHERE id = $1) @> sequence
        ORDER BY sequence DESC LIMIT 1
    ) AS prompted WHERE prompted.detail = 'crew'
);

-- name: FindWhoGaveAgentItsTask :one
SELECT detail FROM agent_events
WHERE session_id = $1 AND kind = 'prompt' AND detail IN ('', 'scheduled', 'rule')
    AND NOT (SELECT rewound FROM agent_sessions WHERE id = $1) @> sequence
ORDER BY sequence DESC LIMIT 1;

-- name: IsLastAgentAnswer :one
SELECT NOT EXISTS (
    SELECT 1 FROM agent_events
    WHERE session_id = $1 AND sequence > sqlc.arg('after') AND kind IN ('prompt', 'message', 'tool', 'result')
        AND NOT (SELECT rewound FROM agent_sessions WHERE id = $1) @> sequence
);

-- name: ListAgentPromptsToRewind :many
SELECT sequence, detail, place, begins FROM agent_events
WHERE session_id = $1 AND sequence >= sqlc.arg('target') AND kind = 'prompt'
    AND NOT (SELECT rewound FROM agent_sessions WHERE id = $1) @> sequence
ORDER BY sequence DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: GetFirstAgentPrompt :one
SELECT body FROM agent_events
WHERE session_id = $1 AND kind = 'prompt'
    AND NOT (SELECT rewound FROM agent_sessions WHERE id = $1) @> sequence
ORDER BY sequence
LIMIT 1;

-- name: ListLinkedAgentForks :many
SELECT id, title, forked_from, forked_at, opinion_of FROM agent_sessions
WHERE forked_from = ANY(sqlc.arg('sources')::uuid[])
    OR opinion_of = ANY(sqlc.arg('sources')::uuid[])
    OR id = ANY(sqlc.arg('origins')::uuid[])
ORDER BY id;

-- name: GetLastWordOfOwner :one
SELECT max(at)::timestamptz AS at FROM agent_events WHERE session_id = $1 AND kind = 'prompt' AND detail = '' HAVING max(at) IS NOT NULL;

-- name: ListAgentSessionsToCount :many
SELECT
    session.id,
    session.provider,
    session.resume_token,
    session.created_at,
    session.updated_at,
    (session.forked_from IS NOT NULL OR session.conversation_from <> '')::boolean AS is_fork,
    ARRAY(SELECT helper.key FROM agent_helpers AS helper WHERE helper.session_id = session.id)::text[] AS helpers
FROM agent_sessions AS session
WHERE session.node_id = sqlc.arg('node_id')
    AND session.resume_token <> ''
    AND (session.tokens_counted_at IS NULL OR session.updated_at > session.tokens_counted_at)
    AND NOT session.id = ANY(sqlc.arg('asked')::uuid[])
ORDER BY session.updated_at DESC, session.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: NoteAgentTokensCounted :exec
UPDATE agent_sessions SET tokens_counted_at = sqlc.arg('counted_at')::timestamptz WHERE id = ANY(sqlc.arg('session_ids')::uuid[]);

-- name: KeepAgentTokens :execrows
INSERT INTO agent_tokens (session_id, conversation, at, input, cache_write, cache_read, output)
SELECT session.id, sqlc.arg('conversation')::text, span.at, span.input, span.cache_write, span.cache_read, span.output
FROM agent_sessions AS session,
    (SELECT
        unnest(sqlc.arg('ats')::timestamptz[]) AS at,
        unnest(sqlc.arg('inputs')::bigint[]) AS input,
        unnest(sqlc.arg('cache_writes')::bigint[]) AS cache_write,
        unnest(sqlc.arg('cache_reads')::bigint[]) AS cache_read,
        unnest(sqlc.arg('outputs')::bigint[]) AS output
    ) AS span
WHERE session.id = sqlc.arg('session_id')
ON CONFLICT (session_id, conversation, at) DO UPDATE SET
    input = excluded.input,
    cache_write = excluded.cache_write,
    cache_read = excluded.cache_read,
    output = excluded.output
WHERE (agent_tokens.input, agent_tokens.cache_write, agent_tokens.cache_read, agent_tokens.output)
    IS DISTINCT FROM (excluded.input, excluded.cache_write, excluded.cache_read, excluded.output);

-- name: SumTokensOfAgentSessions :many
SELECT
    session_id,
    sum(input)::bigint AS input,
    sum(cache_write)::bigint AS cache_write,
    sum(cache_read)::bigint AS cache_read,
    sum(output)::bigint AS output
FROM agent_tokens
WHERE session_id = ANY(sqlc.arg('session_ids')::uuid[])
GROUP BY session_id;

-- name: SumTokensOfAgentProjects :many
SELECT
    session.project_id::uuid AS project_id,
    session.node_id,
    session.provider,
    (used.at >= sqlc.arg('today')::timestamptz)::boolean AS is_today,
    COALESCE(used.at >= week.began, false)::boolean AS is_this_week,
    sum(used.input)::bigint AS input,
    sum(used.cache_write)::bigint AS cache_write,
    sum(used.cache_read)::bigint AS cache_read,
    sum(used.output)::bigint AS output
FROM agent_tokens AS used
JOIN agent_sessions AS session ON session.id = used.session_id
LEFT JOIN (SELECT
        unnest(sqlc.arg('node_ids')::text[]) AS node_id,
        unnest(sqlc.arg('providers')::text[]) AS provider,
        unnest(sqlc.arg('begans')::timestamptz[]) AS began
    ) AS week
    ON week.node_id = session.node_id AND week.provider = session.provider
WHERE used.at >= sqlc.arg('since')::timestamptz AND session.project_id IS NOT NULL
GROUP BY session.project_id, session.node_id, session.provider, is_today, is_this_week
ORDER BY session.project_id, session.node_id, session.provider;

-- name: SumTokensOfAgentDays :many
SELECT
    width_bucket(used.at, sqlc.arg('days')::timestamptz[])::integer AS day,
    session.project_id,
    sum(used.input)::bigint AS input,
    sum(used.cache_write)::bigint AS cache_write,
    sum(used.cache_read)::bigint AS cache_read,
    sum(used.output)::bigint AS output
FROM agent_tokens AS used
JOIN agent_sessions AS session ON session.id = used.session_id
WHERE used.at >= sqlc.arg('since')::timestamptz
GROUP BY day, session.project_id
ORDER BY day, session.project_id;

-- name: ListUncountedAgentProjects :many
SELECT DISTINCT project_id::uuid AS project_id, node_id FROM agent_sessions
WHERE tokens_counted_at IS NULL AND resume_token <> '' AND project_id IS NOT NULL AND updated_at >= sqlc.arg('since')
ORDER BY project_id, node_id;
-- name: CountUnknownAgentMessages :exec
INSERT INTO agent_unknown_messages AS known (node_id, provider, kind, version, count, first_at, last_at)
VALUES ($1, $2, $3, $4, $5, sqlc.arg('now'), sqlc.arg('now'))
ON CONFLICT (node_id, provider, kind) DO UPDATE SET
    version = CASE WHEN excluded.version = '' THEN known.version ELSE excluded.version END,
    count = known.count + excluded.count,
    last_at = greatest(known.last_at, excluded.last_at);

-- name: ForgetUnknownAgentMessages :exec
DELETE FROM agent_unknown_messages WHERE last_at < sqlc.arg('before');

-- name: ForgetKnownAgentMessages :exec
DELETE FROM agent_unknown_messages
WHERE node_id = sqlc.arg('node_id') AND provider = sqlc.arg('provider') AND kind = ANY(sqlc.arg('kinds')::text[]);

-- name: ListUnknownAgentMessages :many
SELECT * FROM agent_unknown_messages
WHERE last_at >= sqlc.arg('since')
ORDER BY provider, node_id, kind;

-- name: CreateAgentTodo :one
INSERT INTO agent_todos (id, session_id, kind, body, choices, goes_on, sequence, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetAgentTodo :one
SELECT * FROM agent_todos WHERE id = $1;

-- name: LockAgentTodo :one
SELECT * FROM agent_todos WHERE id = $1 FOR UPDATE;

-- name: ListOpenAgentTodos :many
SELECT * FROM agent_todos WHERE session_id = $1 AND status = 'open' ORDER BY id;

-- name: ListAgentTodos :many
SELECT todo.*
FROM agent_todos AS todo
JOIN agent_sessions AS session ON session.id = todo.session_id
WHERE todo.id < sqlc.arg('before')::uuid
    AND (sqlc.narg('project_id')::uuid IS NULL OR session.project_id = sqlc.narg('project_id'))
    AND (sqlc.narg('session_id')::uuid IS NULL OR todo.session_id = sqlc.narg('session_id'))
    AND CASE sqlc.arg('state')::text
        WHEN 'settled' THEN todo.status <> 'open'
        WHEN 'later' THEN todo.status = 'open' AND todo.later_until > sqlc.arg('now')::timestamptz
        ELSE todo.status = 'open' AND (todo.later_until IS NULL OR todo.later_until <= sqlc.arg('now')::timestamptz)
    END
ORDER BY todo.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListAgentTodosInReach :many
SELECT todo.*
FROM agent_todos AS todo
JOIN agent_sessions AS session ON session.id = todo.session_id
WHERE (
        session.id = sqlc.arg('session_id')
        OR session.chain_id = sqlc.narg('chain_id')::uuid
        OR session.project_id = sqlc.narg('project_id')::uuid AND session.is_worker
    )
    AND (todo.status = 'open' OR todo.settled_at > sqlc.arg('settled_after')::timestamptz)
ORDER BY todo.id;

-- name: CountOpenAgentTodos :many
SELECT session.project_id::uuid AS project_id, count(*) AS open
FROM agent_todos AS todo
JOIN agent_sessions AS session ON session.id = todo.session_id
WHERE todo.status = 'open' AND (todo.later_until IS NULL OR todo.later_until <= sqlc.arg('now')::timestamptz)
    AND session.project_id = ANY(sqlc.arg('project_ids')::uuid[])
GROUP BY session.project_id;

-- name: ListAgentTodosDueAgain :many
SELECT DISTINCT session_id
FROM agent_todos
WHERE status = 'open' AND later_until > sqlc.arg('after')::timestamptz AND later_until <= sqlc.arg('now')::timestamptz;

-- name: RewordAgentTodo :execrows
UPDATE agent_todos SET kind = $2, body = $3, choices = $4, goes_on = $5, revision = revision + 1
WHERE id = $1 AND status = 'open';

-- name: RemoveOpenAgentTodos :execrows
DELETE FROM agent_todos WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND status = 'open';

-- name: SettleAgentTodo :execrows
UPDATE agent_todos
SET status = sqlc.arg('status'), answer = sqlc.arg('answer'), message_id = sqlc.arg('message_id')::uuid, settled_at = sqlc.arg('settled_at')::timestamptz, later_until = NULL
WHERE id = sqlc.arg('id') AND status = 'open' AND revision = sqlc.arg('revision');

-- name: ChangeAgentTodo :one
UPDATE agent_todos SET status = $2, settled_at = $3, later_until = $4 WHERE id = $1 RETURNING *;

-- name: ListAgentConversationsOnNode :many
SELECT kept.conversation::text
FROM (
    SELECT session.id::text AS conversation FROM agent_sessions AS session WHERE session.node_id = sqlc.arg('node_id')
    UNION
    SELECT session.resume_token FROM agent_sessions AS session WHERE session.node_id = sqlc.arg('node_id')
    UNION
    SELECT used.conversation
    FROM agent_sessions AS session
    JOIN agent_tokens AS used ON used.session_id = session.id
    WHERE session.node_id = sqlc.arg('node_id')
) AS kept
WHERE kept.conversation <> '';

-- name: ListAgentOpinions :many
SELECT sqlc.embed(agent_sessions), coalesce(said.kind, '')::text AS said_kind, coalesce(said.body, '')::text AS said
FROM agent_sessions
LEFT JOIN LATERAL (
    SELECT agent_events.kind, agent_events.body FROM agent_events
    WHERE agent_events.session_id = agent_sessions.id AND agent_events.kind IN ('message', 'error') AND NOT agent_sessions.rewound @> agent_events.sequence
    ORDER BY agent_events.sequence DESC
    LIMIT 1
) AS said ON true
WHERE agent_sessions.opinion_of = sqlc.arg('judged')::uuid
ORDER BY agent_sessions.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListAgentOpinionsToRest :many
SELECT id FROM agent_sessions
WHERE opinion_of IS NOT NULL AND state = 'idle' AND background = 0 AND helpers = 0
    AND NOT EXISTS (SELECT 1 FROM agent_messages WHERE agent_messages.session_id = agent_sessions.id AND agent_messages.status = 'waiting')
ORDER BY id;

-- name: AverageTokensOfAgentOpinions :many
WITH counted AS (
    SELECT session.id, session.provider,
        sum(used.input) AS input, sum(used.cache_write) AS cache_write, sum(used.cache_read) AS cache_read, sum(used.output) AS output,
        row_number() OVER (PARTITION BY session.provider ORDER BY session.id DESC) AS age
    FROM agent_sessions AS session
    JOIN agent_tokens AS used ON used.session_id = session.id
    WHERE session.opinion_of IS NOT NULL
    GROUP BY session.id
)
SELECT provider, avg(input)::bigint AS input, avg(cache_write)::bigint AS cache_write, avg(cache_read)::bigint AS cache_read, avg(output)::bigint AS output
FROM counted
WHERE age <= sqlc.arg('newest')::bigint
GROUP BY provider
ORDER BY provider;

-- name: FindAgentArtifact :one
SELECT * FROM agent_artifacts
WHERE session_id = sqlc.arg('session_id')
    AND (identity = sqlc.arg('identity') OR sqlc.arg('address')::text <> '' AND identity = 'address:' || sqlc.arg('address')::text)
ORDER BY identity = sqlc.arg('identity') DESC
LIMIT 1;

-- name: KnowAgentArtifact :exec
UPDATE agent_artifacts
SET identity = $2, path = $3, address = $4, spellings = $5, seal = $6, content_id = $7
WHERE id = $1;

-- name: ForgetAgentArtifact :exec
DELETE FROM agent_artifacts WHERE id = $1;

-- name: SetAgentArtifactApart :exec
UPDATE agent_artifacts SET identity = 'row:' || id::text WHERE id = $1;

-- name: LeaveAgentArtifact :exec
INSERT INTO agent_artifacts (session_id, identity, kind, title, sequence, left_at, reviewed_at, content_id, sha256, address, spellings, path, seal, recipient, starred_at, size_bytes)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16);

-- name: FindAgentArtifactAt :one
SELECT * FROM agent_artifacts
WHERE session_id = sqlc.arg('session_id') AND sqlc.arg('address')::text = ANY(spellings)
ORDER BY id DESC
LIMIT 1;

-- name: ListAgentArtifacts :many
SELECT * FROM agent_artifacts
WHERE session_id = sqlc.arg('session_id') AND id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: CountAgentArtifacts :many
SELECT
    session_id,
    count(*) AS all_of_them,
    count(*) FILTER (WHERE reviewed_at IS NULL) AS to_review,
    count(*) FILTER (WHERE starred_at IS NOT NULL) AS starred
FROM agent_artifacts
WHERE session_id = ANY(sqlc.arg('session_ids')::uuid[])
GROUP BY session_id;

-- name: ReviewAgentArtifacts :many
UPDATE agent_artifacts AS artifact SET reviewed_at = sqlc.arg('reviewed_at')
WHERE artifact.reviewed_at IS NULL
    AND (
        artifact.id = ANY(sqlc.arg('ids')::uuid[])
        OR artifact.session_id = sqlc.narg('session_id') AND artifact.id <= sqlc.narg('through')
        OR artifact.content_id = ANY(sqlc.arg('content_ids')::uuid[])
        AND artifact.sha256 = (SELECT encode(content.sha256, 'hex') FROM agent_attachments AS content WHERE content.id = artifact.content_id)
    )
RETURNING artifact.session_id;

-- name: FillAgentArtifact :exec
UPDATE agent_artifacts
SET content_id = sqlc.arg('content_id'), sha256 = sqlc.arg('sha256'), address = coalesce(nullif(address, ''), sqlc.arg('address')::text)
WHERE session_id = sqlc.arg('session_id')
    AND (sqlc.arg('address')::text = ANY(spellings) OR path <> '' AND path = sqlc.arg('path'))
    AND (address <> '' OR sha256 = sqlc.arg('sha256'));

-- name: RemoveAgentArtifacts :exec
DELETE FROM agent_artifacts WHERE session_id = $1 AND starred_at IS NULL AND sequence <= sqlc.arg('through');

-- name: TakeStarredAgentArtifactsOutOfChat :exec
UPDATE agent_artifacts SET sequence = 0 WHERE session_id = $1 AND sequence <= sqlc.arg('through');

-- name: ListAllAgentArtifacts :many
SELECT sqlc.embed(artifact), session.title AS session_title, session.removed_through
FROM agent_artifacts AS artifact
JOIN agent_sessions AS session ON session.id = artifact.session_id
WHERE artifact.id < sqlc.arg('before')
    AND (NOT sqlc.arg('to_review')::boolean OR artifact.reviewed_at IS NULL AND NOT session.archived)
    AND (NOT sqlc.arg('starred')::boolean OR artifact.starred_at IS NOT NULL)
    AND (sqlc.arg('kind')::text = '' OR artifact.kind = sqlc.arg('kind')::text)
    AND (sqlc.narg('project_id')::uuid IS NULL OR session.project_id = sqlc.narg('project_id')::uuid)
    AND strpos(
        lower(normalize(concat_ws(E'\n', artifact.title, substring(artifact.path FROM '[^/\\]*$')), NFC) COLLATE "pg_c_utf8"),
        lower(normalize(sqlc.arg('search')::text, NFC) COLLATE "pg_c_utf8")
    ) > 0
ORDER BY artifact.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: GetAgentArtifact :one
SELECT * FROM agent_artifacts WHERE id = $1;

-- name: FindAgentArtifactWithContent :one
SELECT * FROM agent_artifacts WHERE content_id = $1 ORDER BY id DESC LIMIT 1;

-- name: StarAgentArtifact :one
UPDATE agent_artifacts SET starred_at = sqlc.narg('starred_at')
WHERE id = sqlc.arg('id') AND kind <> 'file'
RETURNING *;

-- name: ReviewAllAgentArtifacts :many
UPDATE agent_artifacts SET reviewed_at = sqlc.arg('reviewed_at')
WHERE reviewed_at IS NULL AND id <= sqlc.arg('through')
RETURNING session_id;

-- name: IsAnyAgentArtifactToReview :one
SELECT EXISTS (
    SELECT 1 FROM agent_artifacts AS artifact
    JOIN agent_sessions AS session ON session.id = artifact.session_id
    WHERE artifact.reviewed_at IS NULL AND NOT session.archived
);

-- name: TellAgentArtifacts :many
UPDATE agent_artifacts SET told_at = sqlc.arg('now')
WHERE session_id = sqlc.arg('session_id') AND reviewed_at IS NULL AND told_at IS NULL
RETURNING kind;

-- name: IsAgentArtifactOverdue :one
SELECT (EXISTS (
    SELECT 1 FROM agent_artifacts AS artifact
    JOIN agent_sessions AS session ON session.id = artifact.session_id
    WHERE artifact.reviewed_at IS NULL AND NOT session.archived AND artifact.reminded_at IS NULL AND artifact.left_at < sqlc.arg('left_before')
) AND NOT EXISTS (SELECT 1 FROM agent_artifacts WHERE reminded_at > sqlc.arg('left_before')))::boolean AS is_overdue;

-- name: ListAgentArtifactsWaiting :many
SELECT artifact.id, artifact.kind, artifact.title
FROM agent_artifacts AS artifact
JOIN agent_sessions AS session ON session.id = artifact.session_id
WHERE artifact.reviewed_at IS NULL AND NOT session.archived
ORDER BY artifact.id DESC;

-- name: NoteReminderOfAgentArtifacts :exec
UPDATE agent_artifacts SET reminded_at = sqlc.arg('now') WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: SetAgentAllowance :exec
INSERT INTO agent_session_allowances (session_id, tokens, minutes, tokens_before)
SELECT sqlc.arg('session_id')::uuid, sqlc.narg('tokens')::bigint, sqlc.narg('minutes')::bigint, COALESCE(sum(input + cache_write + output), 0)::bigint
FROM agent_tokens
WHERE agent_tokens.session_id = sqlc.arg('session_id')::uuid
ON CONFLICT (session_id) DO UPDATE SET
    tokens = excluded.tokens,
    minutes = excluded.minutes,
    tokens_before = excluded.tokens_before,
    worked_seconds = 0;

-- name: RenewAgentAllowance :exec
UPDATE agent_session_allowances AS allowance
SET worked_seconds = 0,
    tokens_before = (SELECT COALESCE(sum(used.input + used.cache_write + used.output), 0)::bigint FROM agent_tokens AS used WHERE used.session_id = allowance.session_id)
WHERE allowance.session_id = $1;

-- name: InheritAgentAllowance :exec
INSERT INTO agent_session_allowances (session_id, tokens, minutes, tokens_before, worked_seconds)
SELECT sqlc.arg('heir_id')::uuid, before.tokens, before.minutes,
    before.tokens_before - (SELECT COALESCE(sum(used.input + used.cache_write + used.output), 0)::bigint FROM agent_tokens AS used WHERE used.session_id = before.session_id),
    before.worked_seconds
FROM agent_session_allowances AS before
WHERE before.session_id = sqlc.arg('session_id')::uuid;

-- name: RemoveAgentAllowance :exec
DELETE FROM agent_session_allowances WHERE session_id = $1;

-- name: ListAgentAllowances :many
SELECT
    allowance.session_id,
    allowance.tokens,
    allowance.minutes,
    allowance.worked_seconds,
    GREATEST(0, (SELECT COALESCE(sum(used.input + used.cache_write + used.output), 0) FROM agent_tokens AS used WHERE used.session_id = allowance.session_id) - allowance.tokens_before)::bigint AS used_tokens
FROM agent_session_allowances AS allowance
WHERE allowance.session_id = ANY(sqlc.arg('session_ids')::uuid[]);

-- name: ListAgentSessionsOnAllowance :many
SELECT sqlc.embed(session)
FROM agent_sessions AS session
JOIN agent_session_allowances AS allowance ON allowance.session_id = session.id
WHERE session.state IN ('starting', 'working', 'waiting') OR (session.state = 'idle' AND (session.background > 0 OR session.helpers > 0))
ORDER BY session.id;

-- name: AddWorkToAgentAllowances :exec
UPDATE agent_session_allowances
SET worked_seconds = worked_seconds + sqlc.arg('seconds')::bigint
WHERE session_id = ANY(sqlc.arg('session_ids')::uuid[]);

-- name: ListAgentTurnBeginnings :many
SELECT agent_sessions.id, coalesce(begun.at, agent_sessions.created_at)::timestamptz AS at
FROM agent_sessions
LEFT JOIN LATERAL (
    SELECT event.at FROM agent_events AS event
    WHERE event.session_id = agent_sessions.id
        AND (event.kind = 'prompt' OR event.kind = 'state' AND event.body = 'working')
        AND event.sequence > coalesce((
            SELECT rest.sequence FROM agent_events AS rest
            WHERE rest.session_id = agent_sessions.id AND rest.kind = 'state' AND rest.body IN ('idle', 'stopped', 'failed')
            ORDER BY rest.sequence DESC
            LIMIT 1
        ), 0)
    ORDER BY event.sequence
    LIMIT 1
) AS begun ON true
WHERE agent_sessions.id = ANY(sqlc.arg('session_ids')::uuid[]);

-- name: ListAgentTemplates :many
SELECT * FROM agent_templates ORDER BY lower(name), id;

-- name: CountOtherAgentTemplates :one
SELECT count(*) FROM agent_templates WHERE lower(name) <> lower(sqlc.arg('name')::text);

-- name: SaveAgentTemplate :one
INSERT INTO agent_templates (id, name, prompt, approval_policy, plan_first, targets, changed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (lower(name)) DO UPDATE SET name = excluded.name, prompt = excluded.prompt, approval_policy = excluded.approval_policy,
    plan_first = excluded.plan_first, targets = excluded.targets, changed_at = excluded.changed_at
RETURNING *;

-- name: RemoveAgentTemplate :execrows
DELETE FROM agent_templates WHERE id = $1;
