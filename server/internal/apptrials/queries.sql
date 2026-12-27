-- name: StoreRun :one
INSERT INTO app_runs (device_id, version_code, follows, knows_ends, on_screen_seconds, quiet_seconds, bad_ends, reported_at)
VALUES (@device_id, @version_code, @follows, @knows_ends, @on_screen_seconds, @quiet_seconds, @bad_ends, @reported_at)
ON CONFLICT (device_id) DO UPDATE
SET version_code = excluded.version_code,
    follows = excluded.follows,
    knows_ends = excluded.knows_ends,
    on_screen_seconds = excluded.on_screen_seconds,
    quiet_seconds = excluded.quiet_seconds,
    bad_ends = excluded.bad_ends,
    reported_at = excluded.reported_at
RETURNING *;

-- name: ListRunsSince :many
SELECT app_runs.* FROM app_runs
JOIN devices ON devices.id = app_runs.device_id
WHERE app_runs.reported_at > @since AND devices.removed_at IS NULL
ORDER BY app_runs.device_id;

-- name: BeginTrial :exec
WITH older AS (DELETE FROM app_trials WHERE version_code < @version_code)
INSERT INTO app_trials (version_code, state, began_at)
VALUES (@version_code, 'trying', @began_at)
ON CONFLICT (version_code) DO NOTHING;

-- name: GetTrial :one
SELECT * FROM app_trials WHERE version_code = $1;

-- name: GiveTurn :exec
UPDATE app_trials SET device_id = @device_id, turn_at = @turn_at, heard = @heard WHERE version_code = @version_code;

-- name: HearPhone :exec
UPDATE app_trials SET heard = true WHERE device_id = @device_id AND NOT heard AND state <> 'silent';

-- name: BeginAgain :execrows
UPDATE app_trials SET state = 'trying', began_at = @began_at, device_id = NULL, turn_at = NULL, untold = false
WHERE (device_id = @device_id AND state = 'silent')
   OR (state IN ('trying', 'silent') AND device_id IN (SELECT id FROM devices WHERE removed_at IS NOT NULL));

-- name: DecideTrial :exec
UPDATE app_trials SET state = @state, untold = @untold WHERE version_code = @version_code;

-- name: RememberTold :exec
UPDATE app_trials SET untold = false WHERE version_code = $1;
