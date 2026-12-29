-- name: ListProblems :many
SELECT * FROM problems ORDER BY kind, subject;

-- name: ListOpenProblems :many
SELECT * FROM problems WHERE solved_at IS NULL ORDER BY urgent DESC, since, kind, subject;

-- name: StoreProblem :exec
INSERT INTO problems (kind, subject, device_id, level, urgent, title, detail, action, over, since, solved_at, told_at, told_level, awaits_end, texts)
VALUES (@kind, @subject, @device_id, @level, @urgent, @title, @detail, @action, @over, @since, @solved_at, @told_at, @told_level, @awaits_end, @texts)
ON CONFLICT (kind, subject) DO UPDATE
SET device_id = excluded.device_id,
    level = excluded.level,
    urgent = excluded.urgent,
    title = excluded.title,
    detail = excluded.detail,
    action = excluded.action,
    over = excluded.over,
    since = excluded.since,
    solved_at = excluded.solved_at,
    told_at = excluded.told_at,
    told_level = excluded.told_level,
    awaits_end = excluded.awaits_end,
    texts = excluded.texts;

-- name: CloseProblems :execrows
UPDATE problems SET solved_at = @now::timestamptz, awaits_end = false WHERE kind = @kind AND solved_at IS NULL;

-- name: ListMutedKinds :many
SELECT kind FROM muted_problem_kinds;

-- name: MuteKind :exec
INSERT INTO muted_problem_kinds (kind, muted_at) VALUES (@kind, @muted_at) ON CONFLICT (kind) DO NOTHING;

-- name: UnmuteKind :exec
DELETE FROM muted_problem_kinds WHERE kind = @kind;

-- name: AddStart :exec
INSERT INTO hub_starts (id, version, started_at) VALUES (@id, @version, @started_at);

-- name: EndStart :exec
UPDATE hub_starts SET ended_at = @ended_at::timestamptz, reason = @reason WHERE id = @id;

-- name: ListStarts :many
SELECT * FROM hub_starts ORDER BY started_at DESC, id DESC;

-- name: ForgetStarts :exec
DELETE FROM hub_starts
WHERE id NOT IN (SELECT kept.id FROM hub_starts AS kept ORDER BY kept.started_at DESC, kept.id DESC LIMIT @kept);
