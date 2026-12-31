-- name: FindMockLocation :one
SELECT * FROM mock_locations WHERE device_id = $1;

-- name: LockMockLocation :one
SELECT * FROM mock_locations WHERE device_id = $1 FOR UPDATE;

-- name: ListMockLocations :many
SELECT * FROM mock_locations WHERE state <> 'stopped' ORDER BY device_id;

-- name: ListMockLocationsOfSession :many
SELECT device_id FROM mock_locations WHERE session_id = $1 AND state <> 'stopped' ORDER BY device_id;

-- name: SaveMockLocation :exec
INSERT INTO mock_locations (
    device_id, revision, first_revision, phone_revision, state, problem, points, meters_per_second, repeat, is_paused, travelled,
    since, asked_at, ends_at, starter_name, session_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
ON CONFLICT (device_id) DO UPDATE SET
    revision = EXCLUDED.revision,
    first_revision = EXCLUDED.first_revision,
    phone_revision = EXCLUDED.phone_revision,
    state = EXCLUDED.state,
    problem = EXCLUDED.problem,
    points = EXCLUDED.points,
    meters_per_second = EXCLUDED.meters_per_second,
    repeat = EXCLUDED.repeat,
    is_paused = EXCLUDED.is_paused,
    travelled = EXCLUDED.travelled,
    since = EXCLUDED.since,
    asked_at = EXCLUDED.asked_at,
    ends_at = EXCLUDED.ends_at,
    starter_name = EXCLUDED.starter_name,
    session_id = EXCLUDED.session_id;
