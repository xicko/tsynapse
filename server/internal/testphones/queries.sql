-- name: ListTestPhones :many
SELECT * FROM test_phones ORDER BY device_id;

-- name: IsAnyTestPhone :one
SELECT EXISTS (SELECT 1 FROM test_phones);

-- name: FindTestPhone :one
SELECT * FROM test_phones WHERE device_id = $1;

-- name: AllowTestPhone :execrows
INSERT INTO test_phones (device_id, allowed_at, allowed_by_login, allowed_by_name)
VALUES ($1, $2, $3, $4)
ON CONFLICT (device_id) DO NOTHING;

-- name: ForbidTestPhone :execrows
WITH ended AS (DELETE FROM test_phone_uses WHERE test_phone_uses.device_id = $1 AND NOT is_simulated)
DELETE FROM test_phones WHERE test_phones.device_id = $1;

-- name: SetRest :execrows
UPDATE test_phones SET rests_until = sqlc.narg('rests_until')
WHERE device_id = sqlc.arg('device_id') AND rests_until IS DISTINCT FROM sqlc.narg('rests_until');

-- name: ListOpenUses :many
SELECT * FROM test_phone_uses WHERE ended_at IS NULL ORDER BY device_id;

-- name: FindUseOfSession :one
SELECT * FROM test_phone_uses WHERE session_id = $1 AND ended_at IS NULL;

-- name: FindUseOfPhone :one
SELECT * FROM test_phone_uses WHERE device_id = $1 AND ended_at IS NULL AND NOT is_simulated;

-- name: FindLastUse :one
SELECT * FROM test_phone_uses
WHERE session_id = $1 AND ended_at IS NOT NULL
ORDER BY ended_at DESC
LIMIT 1;

-- name: BeginUse :execrows
INSERT INTO test_phone_uses (id, device_id, session_id, began_at, used_at)
SELECT sqlc.arg('id'), test_phones.device_id, sqlc.arg('session_id'), sqlc.arg('now')::timestamptz, sqlc.arg('now')::timestamptz
FROM test_phones
WHERE test_phones.device_id = sqlc.arg('device_id')
    AND (test_phones.rests_until IS NULL OR test_phones.rests_until <= sqlc.arg('now')::timestamptz)
ON CONFLICT DO NOTHING;

-- name: BeginSimulatedUse :execrows
INSERT INTO test_phone_uses (id, device_id, session_id, began_at, used_at, is_simulated)
VALUES (sqlc.arg('id'), sqlc.arg('node_id'), sqlc.arg('session_id'), sqlc.arg('now')::timestamptz, sqlc.arg('now')::timestamptz, true)
ON CONFLICT DO NOTHING;

-- name: NoteUse :execrows
UPDATE test_phone_uses SET used_at = sqlc.arg('now')::timestamptz WHERE id = sqlc.arg('id') AND ended_at IS NULL;

-- name: EndUse :execrows
UPDATE test_phone_uses SET ended_at = sqlc.arg('now')::timestamptz, ended_by = sqlc.arg('ended_by')
WHERE id = sqlc.arg('id') AND ended_at IS NULL;

-- name: EndUnused :execrows
UPDATE test_phone_uses SET ended_at = sqlc.arg('now')::timestamptz, ended_by = 'unused'
WHERE id = sqlc.arg('id') AND ended_at IS NULL AND used_at <= sqlc.arg('unused_since')::timestamptz;
