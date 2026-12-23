-- name: GetSettings :one
SELECT enabled, hour, time_zone, kept, enabled_at, warned_at, tried_at FROM backup_settings;

-- name: UpdateSettings :one
UPDATE backup_settings
SET enabled_at = CASE WHEN sqlc.narg('enabled')::boolean AND NOT enabled THEN sqlc.arg('now')::timestamptz ELSE enabled_at END,
    enabled = coalesce(sqlc.narg('enabled'), enabled),
    hour = coalesce(sqlc.narg('hour'), hour),
    time_zone = coalesce(sqlc.narg('time_zone'), time_zone),
    kept = coalesce(sqlc.narg('kept'), kept)
RETURNING enabled, hour, time_zone, kept, enabled_at, warned_at, tried_at;

-- name: SetWarned :exec
UPDATE backup_settings SET warned_at = sqlc.narg('warned_at')::timestamptz;

-- name: SetTried :exec
UPDATE backup_settings SET tried_at = sqlc.arg('tried_at')::timestamptz;

-- name: AddRun :exec
INSERT INTO backup_runs (id, started_at, finished_at, name, size_bytes, files, lost_files, damaged_files, problem)
VALUES (
    sqlc.arg('id'), sqlc.arg('started_at'), sqlc.arg('finished_at'), sqlc.narg('name'), sqlc.arg('size_bytes'),
    sqlc.arg('files'), sqlc.arg('lost_files'), sqlc.arg('damaged_files'), sqlc.narg('problem')
);

-- name: GetLastRun :many
SELECT * FROM backup_runs ORDER BY finished_at DESC, id DESC LIMIT 1;

-- name: GetMostDamaged :one
SELECT coalesce(max(damaged_files), 0)::bigint FROM backup_runs WHERE finished_at > sqlc.arg('after')::timestamptz;

-- name: DeleteOldRuns :exec
DELETE FROM backup_runs WHERE finished_at < sqlc.arg('before')::timestamptz;
