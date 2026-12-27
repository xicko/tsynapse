-- name: ListNotes :many
SELECT * FROM notes
WHERE id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: CreateNote :one
INSERT INTO notes (device_id, device_name, body, created_at, idempotency_key)
VALUES ($1, $2, $3, $4, sqlc.narg('idempotency_key'))
ON CONFLICT (device_id, idempotency_key) WHERE idempotency_key IS NOT NULL DO NOTHING
RETURNING *;

-- name: GetRepeatedNote :one
SELECT * FROM notes
WHERE device_id = $1 AND idempotency_key = sqlc.arg('idempotency_key')::text;

-- name: DeleteNote :execrows
DELETE FROM notes WHERE id = $1;

-- name: ListDirectNotes :many
SELECT * FROM notes_direct
WHERE least(device_id, recipient_id) = least(@caller_id::text, @other_id::text)
    AND greatest(device_id, recipient_id) = greatest(@caller_id::text, @other_id::text)
    AND id < @before
ORDER BY id DESC
LIMIT @row_limit::bigint;

-- name: ListChats :many
SELECT sqlc.embed(latest),
    EXISTS (
        SELECT 1 FROM notes_direct AS heard
        WHERE heard.recipient_id = @caller_id AND heard.device_id IN (latest.device_id, latest.recipient_id)
    ) AS has_heard
FROM notes_direct AS latest
WHERE latest.id IN (
    SELECT DISTINCT ON (least(device_id, recipient_id), greatest(device_id, recipient_id)) id FROM notes_direct
    WHERE @caller_id::text IN (device_id, recipient_id)
    ORDER BY least(device_id, recipient_id), greatest(device_id, recipient_id), id DESC
)
ORDER BY latest.id DESC;

-- name: HasHeardFrom :one
SELECT EXISTS (SELECT 1 FROM notes_direct WHERE recipient_id = @caller_id AND device_id = @other_id);

-- name: CreateDirectNote :one
INSERT INTO notes_direct (device_id, device_name, recipient_id, recipient_name, body, created_at, idempotency_key)
VALUES (@device_id, @device_name, @recipient_id, @recipient_name, @body, @created_at, sqlc.narg('idempotency_key'))
ON CONFLICT (device_id, idempotency_key) WHERE idempotency_key IS NOT NULL DO NOTHING
RETURNING *;

-- name: GetRepeatedDirectNote :one
SELECT * FROM notes_direct
WHERE device_id = @device_id AND idempotency_key = sqlc.arg('idempotency_key')::text;

-- name: DeleteDirectNote :one
DELETE FROM notes_direct
WHERE id = @id AND @caller_id::text IN (device_id, recipient_id)
RETURNING *;

-- name: NoteDelivered :many
UPDATE notes_direct SET delivered_at = @delivered_at::timestamptz
WHERE id = ANY (@ids::uuid[]) AND device_id = @sender_id AND recipient_id = @caller_id AND delivered_at IS NULL
RETURNING id;

-- name: DeleteAbandonedChats :execrows
DELETE FROM notes_direct
WHERE created_at < @before::timestamptz
    AND NOT EXISTS (
        SELECT 1 FROM devices
        WHERE devices.id IN (notes_direct.device_id, notes_direct.recipient_id)
            AND (devices.removed_at IS NULL OR devices.removed_at >= @before::timestamptz)
    );
