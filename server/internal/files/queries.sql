-- name: ListFiles :many
SELECT * FROM files
WHERE completed_at IS NOT NULL
  AND (expires_at IS NULL OR expires_at > sqlc.arg('now')::timestamptz)
  AND id < sqlc.arg('before')
  AND strpos(lower(name), lower(sqlc.arg('search')::text)) > 0
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: GetFile :one
SELECT * FROM files
WHERE id = sqlc.arg('id')
  AND completed_at IS NOT NULL
  AND (expires_at IS NULL OR expires_at > sqlc.arg('now')::timestamptz);

-- name: GetUpload :one
SELECT * FROM files
WHERE id = sqlc.arg('id')
  AND (completed_at IS NOT NULL OR updated_at > sqlc.arg('moved_after')::timestamptz)
  AND (expires_at IS NULL OR expires_at > sqlc.arg('now')::timestamptz);

-- name: GetRepeatedUpload :one
SELECT * FROM files
WHERE device_id = sqlc.arg('device_id')
  AND idempotency_key = sqlc.arg('idempotency_key')::text
  AND (completed_at IS NOT NULL OR updated_at > sqlc.arg('moved_after')::timestamptz)
  AND (expires_at IS NULL OR expires_at > sqlc.arg('now')::timestamptz)
ORDER BY id DESC
LIMIT 1;

-- name: CreateUpload :one
INSERT INTO files (id, device_id, recipient_id, name, media_type, size_bytes, sha256, expires_at, keep_seconds, idempotency_key, completed_at, created_at, updated_at)
VALUES (
    sqlc.arg('id'), sqlc.arg('device_id'), sqlc.narg('recipient_id'), sqlc.arg('name'), sqlc.arg('media_type'), sqlc.arg('size_bytes'),
    sqlc.arg('sha256'), sqlc.narg('expires_at'), sqlc.narg('keep_seconds'), sqlc.narg('idempotency_key'),
    sqlc.narg('completed_at'), sqlc.arg('now'), sqlc.arg('now')
)
RETURNING *;

-- name: ContinueUpload :execrows
UPDATE files SET updated_at = sqlc.arg('now') WHERE id = sqlc.arg('id') AND completed_at IS NULL;

-- name: AdvanceUpload :execrows
UPDATE files
SET received_bytes = sqlc.arg('received_bytes'),
    hash_state = sqlc.arg('hash_state'),
    updated_at = sqlc.arg('now')
WHERE id = sqlc.arg('id')
  AND completed_at IS NULL
  AND received_bytes = sqlc.arg('previous_bytes');

-- name: CompleteUpload :execrows
UPDATE files
SET received_bytes = size_bytes,
    sha256 = sqlc.arg('sha256'),
    view_type = sqlc.narg('view_type'),
    hash_state = NULL,
    expires_at = sqlc.narg('expires_at')::timestamptz,
    completed_at = sqlc.arg('now')::timestamptz,
    updated_at = sqlc.arg('now')::timestamptz
WHERE id = sqlc.arg('id')
  AND completed_at IS NULL
  AND received_bytes = sqlc.arg('previous_bytes');

-- name: ListFilesWithoutViewType :many
SELECT id, name FROM files
WHERE view_type IS NULL
  AND completed_at IS NOT NULL
  AND size_bytes > 0
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: SetViewType :exec
UPDATE files SET view_type = sqlc.arg('view_type')::text WHERE id = sqlc.arg('id');

-- name: GetThumbnail :one
SELECT content FROM file_thumbnails WHERE file_id = sqlc.arg('file_id');

-- name: SaveThumbnail :execrows
WITH pictured AS (
    UPDATE files SET has_thumbnail = true WHERE id = sqlc.arg('file_id') RETURNING id
)
INSERT INTO file_thumbnails (file_id, content, created_at)
SELECT pictured.id, sqlc.arg('content'), sqlc.arg('now') FROM pictured
ON CONFLICT (file_id) DO UPDATE SET content = excluded.content, created_at = excluded.created_at;

-- name: HaveNoThumbnail :exec
UPDATE files SET has_thumbnail = false WHERE id = sqlc.arg('id') AND has_thumbnail IS NULL;

-- name: ListWaitingFiles :many
SELECT * FROM files
WHERE recipient_id = sqlc.arg('recipient_id')::text
  AND id > sqlc.arg('after')
  AND delivered_at IS NULL
  AND completed_at IS NOT NULL
  AND (expires_at IS NULL OR expires_at > sqlc.arg('now')::timestamptz)
ORDER BY id
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ReportDelivery :many
UPDATE files
SET delivered_at = CASE WHEN sqlc.narg('problem')::text IS NULL THEN sqlc.arg('now')::timestamptz END,
    delivery_problem = sqlc.narg('problem')::text,
    expires_at = CASE WHEN sqlc.narg('problem')::text IS NULL
        THEN coalesce(sqlc.arg('now')::timestamptz + make_interval(secs => keep_seconds), expires_at)
        ELSE expires_at
    END,
    updated_at = sqlc.arg('now')::timestamptz
WHERE id = sqlc.arg('id')
  AND recipient_id = sqlc.arg('recipient_id')::text
  AND completed_at IS NOT NULL
  AND delivered_at IS NULL
  AND (sqlc.narg('problem')::text IS NULL OR delivery_problem IS DISTINCT FROM sqlc.narg('problem')::text)
RETURNING *;

-- name: RecordArrival :execrows
INSERT INTO file_arrivals (id, recipient_id, sender_id, transfer_key, name, size_bytes, way, arrived_at)
VALUES (
    sqlc.arg('id'), sqlc.arg('recipient_id'), sqlc.arg('sender_id'), sqlc.arg('transfer_key'),
    sqlc.arg('name'), sqlc.arg('size_bytes'), sqlc.arg('way'), sqlc.arg('arrived_at')
)
ON CONFLICT (recipient_id, sender_id, transfer_key) DO NOTHING;

-- name: ListArrivals :many
SELECT * FROM file_arrivals
WHERE id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: DeleteArrivals :execrows
DELETE FROM file_arrivals WHERE arrived_at <= sqlc.arg('arrived_before')::timestamptz;

-- name: DiscardUpload :execrows
DELETE FROM files WHERE id = $1 AND completed_at IS NULL;

-- name: DeleteFile :execrows
DELETE FROM files WHERE id = $1 AND completed_at IS NOT NULL;

-- name: ExtendWaiting :execrows
UPDATE files
SET expires_at = sqlc.arg('soonest')::timestamptz,
    warned_at = NULL
WHERE id = sqlc.arg('id')
  AND recipient_id = sqlc.arg('recipient_id')::text
  AND delivered_at IS NULL
  AND completed_at IS NOT NULL
  AND keep_seconds IS NOT NULL
  AND expires_at < sqlc.arg('soonest')::timestamptz;

-- name: WarnUndelivered :many
UPDATE files
SET warned_at = sqlc.arg('now')::timestamptz,
    expires_at = CASE WHEN keep_seconds IS NULL
        THEN expires_at
        ELSE greatest(expires_at, sqlc.arg('soonest')::timestamptz)
    END
WHERE recipient_id IS NOT NULL
  AND delivered_at IS NULL
  AND completed_at IS NOT NULL
  AND warned_at IS NULL
  AND expires_at <= sqlc.arg('soonest')::timestamptz
  AND (keep_seconds IS NOT NULL OR (
      expires_at > sqlc.arg('now')::timestamptz
      AND expires_at - completed_at > sqlc.arg('soonest')::timestamptz - sqlc.arg('now')::timestamptz
  ))
RETURNING *;

-- name: DeleteExpired :many
DELETE FROM files
WHERE expires_at <= sqlc.arg('now')::timestamptz
   OR (completed_at IS NULL AND updated_at <= sqlc.arg('stopped_before')::timestamptz AND id <> ALL(sqlc.arg('arriving')::uuid[]))
RETURNING *;

-- name: SumStoredBytes :one
SELECT coalesce(sum(size_bytes), 0)::bigint FROM files WHERE completed_at IS NOT NULL;

-- name: SumUnfinishedBytes :one
SELECT coalesce(sum(received_bytes), 0)::bigint AS received,
    coalesce(sum(size_bytes - received_bytes) FILTER (
        WHERE updated_at > sqlc.arg('active_after')::timestamptz OR id = ANY(sqlc.arg('arriving')::uuid[])
    ), 0)::bigint AS promised,
    coalesce(sum(received_bytes) FILTER (
        WHERE updated_at <= sqlc.arg('stopped_before')::timestamptz AND id <> ALL(sqlc.arg('arriving')::uuid[])
    ), 0)::bigint AS reclaimable
FROM files
WHERE completed_at IS NULL;

-- name: ReclaimUploads :many
WITH stopped AS (
    SELECT id,
        sum(received_bytes) OVER (ORDER BY updated_at, id) - received_bytes AS freed_before,
        sum(received_bytes) OVER () AS total
    FROM files
    WHERE completed_at IS NULL
      AND received_bytes > 0
      AND updated_at <= sqlc.arg('stopped_before')::timestamptz
      AND id <> ALL(sqlc.arg('arriving')::uuid[])
)
DELETE FROM files USING stopped
WHERE files.id = stopped.id
  AND stopped.freed_before < sqlc.arg('missing')::bigint
  AND stopped.total >= sqlc.arg('missing')::bigint
  AND files.completed_at IS NULL
  AND files.updated_at <= sqlc.arg('stopped_before')::timestamptz
RETURNING files.id;

-- name: ListFileIDs :many
SELECT id FROM files WHERE id > sqlc.arg('after') ORDER BY id LIMIT sqlc.arg('row_limit')::bigint;

-- name: FindFileIDs :many
SELECT id FROM files WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: DeleteLostFile :many
DELETE FROM files WHERE id = $1 RETURNING (completed_at IS NOT NULL)::boolean AS completed;

-- name: HasFiles :one
SELECT EXISTS (SELECT 1 FROM files);

-- name: GetFileStoreID :one
SELECT id FROM file_store;

-- name: SetFileStoreID :exec
UPDATE file_store SET id = $1;
