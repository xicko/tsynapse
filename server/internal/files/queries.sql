-- name: ListFiles :many
SELECT * FROM files
WHERE completed_at IS NOT NULL
  AND (expires_at IS NULL OR expires_at > sqlc.arg('now')::timestamptz)
  AND id < sqlc.arg('before')
  AND strpos(lower(name), lower(sqlc.arg('search')::text)) > 0
  AND (sqlc.narg('group_id')::uuid IS NULL OR group_id = sqlc.narg('group_id')::uuid)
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
INSERT INTO files (id, device_id, recipient_id, name, media_type, size_bytes, sha256, expires_at, keep_seconds, idempotency_key, group_id, folder, completed_at, created_at, updated_at)
VALUES (
    sqlc.arg('id'), sqlc.arg('device_id'), sqlc.narg('recipient_id'), sqlc.arg('name'), sqlc.arg('media_type'), sqlc.arg('size_bytes'),
    sqlc.arg('sha256'), sqlc.narg('expires_at'), sqlc.narg('keep_seconds'), sqlc.narg('idempotency_key'),
    sqlc.narg('group_id'), sqlc.arg('folder'), sqlc.narg('completed_at'), sqlc.arg('now'), sqlc.arg('now')
)
RETURNING *;

-- name: KeepFile :one
INSERT INTO files (id, device_id, name, media_type, size_bytes, received_bytes, sha256, view_type, project_name, completed_at, created_at, updated_at)
VALUES (
    sqlc.arg('id'), sqlc.arg('device_id'), sqlc.arg('name'), sqlc.arg('media_type'), sqlc.arg('size_bytes'), sqlc.arg('size_bytes'),
    sqlc.arg('sha256'), sqlc.arg('view_type')::text, sqlc.arg('project_name'), sqlc.arg('now')::timestamptz, sqlc.arg('now')::timestamptz, sqlc.arg('now')::timestamptz
)
RETURNING *;

-- name: FindKeptContent :one
SELECT * FROM files
WHERE sha256 = sqlc.arg('sha256')::bytea
  AND size_bytes = sqlc.arg('size_bytes')
  AND group_id IS NULL
  AND completed_at IS NOT NULL
  AND expires_at IS NULL
ORDER BY id DESC
LIMIT 1;

-- name: ListNamesLike :many
SELECT name FROM files
WHERE group_id IS NULL
  AND completed_at IS NOT NULL
  AND strpos(lower(name), lower(sqlc.arg('beginning')::text)) = 1;

-- name: FindSent :many
SELECT sent.id, sent.sha256::bytea AS sha256, sent.is_group::boolean AS is_group
FROM (
    SELECT files.id, files.sha256, false AS is_group FROM files
    WHERE files.device_id = sqlc.arg('device_id')
      AND files.name = sqlc.arg('name')
      AND files.size_bytes = sqlc.arg('size_bytes')::bigint
      AND files.group_id IS NULL
      AND files.completed_at IS NOT NULL
      AND files.expires_at IS NULL
    UNION ALL
    SELECT file_groups.id, ''::bytea AS sha256, true AS is_group FROM file_groups
    JOIN files AS inside ON inside.group_id = file_groups.id
    WHERE file_groups.device_id = sqlc.arg('device_id')
      AND file_groups.name = sqlc.arg('name')
      AND inside.completed_at IS NOT NULL
      AND inside.expires_at IS NULL
    GROUP BY file_groups.id
    HAVING sum(inside.size_bytes) = sqlc.arg('size_bytes')::bigint
) AS sent
ORDER BY sent.id DESC
LIMIT 20;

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

-- name: GetPreview :one
SELECT files.preview_id, files.preview_sha256, file_thumbnails.content AS thumbnail
FROM files
LEFT JOIN file_thumbnails ON file_thumbnails.file_id = files.id
WHERE files.id = sqlc.arg('file_id');

-- name: LockPreview :one
SELECT preview_id FROM files WHERE id = sqlc.arg('file_id') FOR UPDATE;

-- name: SetPreview :exec
UPDATE files
SET has_thumbnail = true,
    preview_id = sqlc.arg('preview_id')::uuid,
    preview_bytes = sqlc.arg('preview_bytes')::bigint,
    preview_sha256 = sqlc.arg('preview_sha256')::bytea
WHERE id = sqlc.arg('file_id');

-- name: ForgetPreview :execrows
UPDATE files
SET has_thumbnail = NULL,
    preview_id = NULL,
    preview_bytes = NULL,
    preview_sha256 = NULL
WHERE id = sqlc.arg('id') AND preview_id = sqlc.arg('preview_id')::uuid;

-- name: FindPreviewIDs :many
SELECT preview_id::uuid FROM files WHERE preview_id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ListThumbnails :many
SELECT * FROM file_thumbnails ORDER BY file_id LIMIT sqlc.arg('row_limit')::bigint;

-- name: DropThumbnail :execrows
DELETE FROM file_thumbnails
WHERE file_id = sqlc.arg('file_id')
  AND created_at = coalesce(sqlc.narg('created_at')::timestamptz, created_at);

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

-- name: LockOffer :one
SELECT * FROM file_offers
WHERE sender_id = sqlc.arg('sender_id') AND transfer_key = sqlc.arg('transfer_key')
FOR UPDATE;

-- name: CreateOffer :one
INSERT INTO file_offers (id, sender_id, recipient_id, transfer_key, name, media_type, size_bytes, sha256, group_key, group_name, group_count, folder, port, fetch_key, proof_key, open_until, created_at, updated_at)
VALUES (
    sqlc.arg('id'), sqlc.arg('sender_id'), sqlc.arg('recipient_id'), sqlc.arg('transfer_key'), sqlc.arg('name'), sqlc.arg('media_type'),
    sqlc.arg('size_bytes'), sqlc.arg('sha256'), sqlc.narg('group_key'), sqlc.narg('group_name'), sqlc.narg('group_count'), sqlc.arg('folder'),
    sqlc.arg('port'), sqlc.arg('fetch_key')::text, sqlc.arg('proof_key')::text, sqlc.arg('open_until')::timestamptz, sqlc.arg('now'), sqlc.arg('now')
)
RETURNING *;

-- name: ReopenOffer :one
UPDATE file_offers
SET port = sqlc.arg('port'),
    fetch_key = sqlc.arg('fetch_key')::text,
    proof_key = sqlc.arg('proof_key')::text,
    open_until = sqlc.arg('open_until')::timestamptz,
    problem = NULL,
    updated_at = sqlc.arg('now')
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: RenewOffer :exec
UPDATE file_offers
SET open_until = sqlc.arg('open_until')::timestamptz,
    updated_at = sqlc.arg('now')
WHERE id = sqlc.arg('id')
  AND open_until > sqlc.arg('now')::timestamptz;

-- name: GetOffer :one
SELECT * FROM file_offers
WHERE id = sqlc.arg('id')
  AND (sender_id = sqlc.arg('device_id')::text OR recipient_id = sqlc.arg('device_id')::text);

-- name: FindOffer :one
SELECT * FROM file_offers
WHERE sender_id = sqlc.arg('sender_id') AND transfer_key = sqlc.arg('transfer_key');

-- name: CloseOffer :exec
UPDATE file_offers
SET open_until = NULL, fetch_key = NULL, proof_key = NULL, updated_at = sqlc.arg('now')
WHERE id = sqlc.arg('id')
  AND sender_id = sqlc.arg('sender_id')
  AND open_until IS NOT NULL;

-- name: AnswerOffer :many
UPDATE file_offers
SET taken_at = CASE WHEN sqlc.narg('problem')::text IS NULL THEN sqlc.arg('now')::timestamptz END,
    problem = sqlc.narg('problem')::text,
    open_until = NULL,
    fetch_key = NULL,
    proof_key = NULL,
    updated_at = sqlc.arg('now')::timestamptz
WHERE id = sqlc.arg('id')
  AND recipient_id = sqlc.arg('recipient_id')::text
  AND taken_at IS NULL
  AND (sqlc.narg('problem')::text IS NULL OR problem IS DISTINCT FROM sqlc.narg('problem')::text)
RETURNING *;

-- name: ListOpenOffers :many
SELECT * FROM file_offers
WHERE file_offers.recipient_id = sqlc.arg('recipient_id')::text
  AND file_offers.id > sqlc.arg('after')
  AND file_offers.open_until > sqlc.arg('now')::timestamptz
  AND NOT EXISTS (SELECT 1 FROM files WHERE files.id = file_offers.id AND files.completed_at IS NOT NULL)
ORDER BY file_offers.id
LIMIT sqlc.arg('row_limit')::bigint;

-- name: CloseSilentOffers :exec
UPDATE file_offers
SET open_until = NULL, fetch_key = NULL, proof_key = NULL
WHERE open_until <= sqlc.arg('now')::timestamptz;

-- name: ForgetOffers :exec
DELETE FROM file_offers WHERE updated_at <= sqlc.arg('updated_before');

-- name: RecordArrival :execrows
INSERT INTO file_arrivals (id, recipient_id, sender_id, transfer_key, name, size_bytes, way, arrived_at, group_key, group_name, group_count)
VALUES (
    sqlc.arg('id'), sqlc.arg('recipient_id'), sqlc.arg('sender_id'), sqlc.arg('transfer_key'),
    sqlc.arg('name'), sqlc.arg('size_bytes'), sqlc.arg('way'), sqlc.arg('arrived_at'),
    sqlc.narg('group_key'), sqlc.narg('group_name'), sqlc.narg('group_count')
)
ON CONFLICT (recipient_id, sender_id, transfer_key) DO NOTHING;

-- name: ListArrivals :many
SELECT sqlc.embed(file_arrivals), (
    SELECT count(*) FROM file_arrivals AS others
    WHERE others.recipient_id = file_arrivals.recipient_id
      AND others.sender_id = file_arrivals.sender_id
      AND others.group_key = file_arrivals.group_key
)::bigint AS arrived_in_group
FROM file_arrivals
WHERE file_arrivals.id < sqlc.arg('before')
ORDER BY file_arrivals.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: DeleteArrivals :execrows
DELETE FROM file_arrivals WHERE arrived_at <= sqlc.arg('arrived_before')::timestamptz;

-- name: DiscardUpload :many
DELETE FROM files WHERE id = $1 AND completed_at IS NULL RETURNING *;

-- name: DeleteFiles :many
DELETE FROM files
WHERE id = ANY(sqlc.arg('ids')::uuid[])
  AND completed_at IS NOT NULL
RETURNING *;

-- name: DeleteFilesOfGroups :many
DELETE FROM files WHERE group_id = ANY(sqlc.arg('group_ids')::uuid[]) RETURNING *;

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
RETURNING files.id, files.preview_id;

-- name: ListFileIDs :many
SELECT id FROM files WHERE id > sqlc.arg('after') ORDER BY id LIMIT sqlc.arg('row_limit')::bigint;

-- name: FindFileIDs :many
SELECT id FROM files WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: DeleteLostFile :many
DELETE FROM files WHERE id = $1 RETURNING *;

-- name: HasFiles :one
SELECT EXISTS (SELECT 1 FROM files);

-- name: GetFileStoreID :one
SELECT id FROM file_store;

-- name: SetFileStoreID :exec
UPDATE file_store SET id = $1;

-- name: JoinGroup :one
INSERT INTO file_groups (id, device_id, recipient_id, key, name, expected_count, created_at)
VALUES (
    sqlc.arg('id'), sqlc.arg('device_id'), sqlc.narg('recipient_id'), sqlc.arg('key'),
    sqlc.arg('name'), sqlc.arg('expected_count'), sqlc.arg('created_at')
)
ON CONFLICT (device_id, key) DO UPDATE SET key = excluded.key
RETURNING *;

-- name: ArriveInGroup :exec
UPDATE file_groups
SET arrived_count = arrived_count + (sqlc.arg('file_id')::uuid <> ALL(arrived_files))::integer,
    arrived_files = array_remove(arrived_files, sqlc.arg('file_id')::uuid) || sqlc.arg('file_id')::uuid,
    arrived_at = sqlc.arg('now')::timestamptz
WHERE id = sqlc.arg('id');

-- name: IsGroupFull :one
SELECT EXISTS (
    SELECT 1 FROM file_groups
    WHERE file_groups.id = sqlc.arg('id')
      AND file_groups.expected_count <= (
          SELECT count(*) FROM files
          WHERE files.group_id = file_groups.id
            AND files.completed_at IS NOT NULL
            AND (files.expires_at IS NULL OR files.expires_at > sqlc.arg('now')::timestamptz)
      )
);

-- name: TellCompleteGroup :many
UPDATE file_groups SET told_count = arrived_count
WHERE id = sqlc.arg('id')
  AND arrived_count >= expected_count
  AND told_count < expected_count
RETURNING *;

-- name: TellSettledGroups :many
UPDATE file_groups SET told_count = arrived_count
WHERE told_count = 0
  AND recipient_id IS NULL
  AND deleted_at IS NULL
  AND arrived_at <= sqlc.arg('settled_before')::timestamptz
RETURNING *;

-- name: CloseGroups :many
UPDATE file_groups SET deleted_at = sqlc.arg('now')::timestamptz
WHERE id = ANY(sqlc.arg('ids')::uuid[])
  AND deleted_at IS NULL
RETURNING id;

-- name: ForgetEmptyGroups :exec
DELETE FROM file_groups
WHERE file_groups.created_at < sqlc.arg('created_before')
  AND NOT EXISTS (SELECT 1 FROM files WHERE files.group_id = file_groups.id);

-- name: ListEmptyGroups :many
SELECT id FROM file_groups
WHERE id = ANY(sqlc.arg('ids')::uuid[])
  AND NOT EXISTS (SELECT 1 FROM files WHERE files.group_id = file_groups.id);

-- name: ListGroupFiles :many
SELECT * FROM files
WHERE group_id = sqlc.arg('group_id')::uuid
  AND completed_at IS NOT NULL
  AND (expires_at IS NULL OR expires_at > sqlc.arg('now')::timestamptz)
ORDER BY folder, name, id;

-- name: SummarizeGroups :many
SELECT file_groups.id, file_groups.device_id, file_groups.recipient_id, file_groups.name, file_groups.created_at,
    greatest(file_groups.expected_count - file_groups.arrived_count - (
        SELECT count(*) FROM file_arrivals AS straight
        WHERE straight.sender_id = file_groups.device_id
          AND straight.recipient_id = file_groups.recipient_id
          AND straight.group_key = file_groups.key
          AND straight.way = 'direct'
          AND NOT EXISTS (
              SELECT 1 FROM files AS here
              WHERE here.group_id = file_groups.id AND here.idempotency_key = straight.transfer_key
          )
    ), 0)::bigint AS missing,
    count(*)::bigint AS arrived,
    count(files.delivered_at)::bigint AS delivered,
    sum(files.size_bytes)::bigint AS size_bytes,
    max(files.completed_at)::timestamptz AS last_arrived_at,
    (
        SELECT expiring.expires_at FROM files AS expiring
        WHERE expiring.group_id = file_groups.id
          AND expiring.completed_at IS NOT NULL
          AND expiring.expires_at > sqlc.arg('now')::timestamptz
        ORDER BY expiring.expires_at
        LIMIT 1
    ) AS expires_at,
    ((array_agg(files.id ORDER BY files.id) FILTER (
        WHERE coalesce(files.has_thumbnail, files.view_type = ANY(sqlc.arg('drawn_types')::text[]))
    ))[1:4])::uuid[] AS previews
FROM file_groups
JOIN files ON files.group_id = file_groups.id
WHERE file_groups.id = ANY(sqlc.arg('ids')::uuid[])
  AND files.completed_at IS NOT NULL
  AND (files.expires_at IS NULL OR files.expires_at > sqlc.arg('now')::timestamptz)
GROUP BY file_groups.id;

-- name: ListNewestEntries :many
WITH present AS (
    SELECT files.id, files.group_id, strpos(lower(files.name), lower(sqlc.arg('search')::text)) > 0 AS is_found
    FROM files
    WHERE files.completed_at IS NOT NULL
      AND (files.expires_at IS NULL OR files.expires_at > sqlc.arg('now')::timestamptz)
), entries AS (
    (
        SELECT present.id, false AS is_group FROM present
        WHERE present.group_id IS NULL
          AND present.id < sqlc.arg('before')::uuid
          AND present.is_found
        ORDER BY present.id DESC
        LIMIT sqlc.arg('row_limit')::bigint
    )
    UNION ALL
    (
        SELECT file_groups.id, true AS is_group FROM file_groups
        WHERE file_groups.id < sqlc.arg('before')::uuid
          AND EXISTS (
              SELECT 1 FROM present
              WHERE present.group_id = file_groups.id
                AND (present.is_found OR strpos(lower(file_groups.name), lower(sqlc.arg('search')::text)) > 0)
          )
        ORDER BY file_groups.id DESC
        LIMIT sqlc.arg('row_limit')::bigint
    )
)
SELECT entries.id, entries.is_group::boolean AS is_group FROM entries
ORDER BY entries.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListOldestEntries :many
WITH present AS (
    SELECT files.id, files.group_id, strpos(lower(files.name), lower(sqlc.arg('search')::text)) > 0 AS is_found
    FROM files
    WHERE files.completed_at IS NOT NULL
      AND (files.expires_at IS NULL OR files.expires_at > sqlc.arg('now')::timestamptz)
), entries AS (
    (
        SELECT present.id, false AS is_group FROM present
        WHERE present.group_id IS NULL
          AND present.id > sqlc.arg('after')::uuid
          AND present.is_found
        ORDER BY present.id ASC
        LIMIT sqlc.arg('row_limit')::bigint
    )
    UNION ALL
    (
        SELECT file_groups.id, true AS is_group FROM file_groups
        WHERE file_groups.id > sqlc.arg('after')::uuid
          AND EXISTS (
              SELECT 1 FROM present
              WHERE present.group_id = file_groups.id
                AND (present.is_found OR strpos(lower(file_groups.name), lower(sqlc.arg('search')::text)) > 0)
          )
        ORDER BY file_groups.id ASC
        LIMIT sqlc.arg('row_limit')::bigint
    )
)
SELECT entries.id, entries.is_group::boolean AS is_group FROM entries
ORDER BY entries.id ASC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListLargestEntries :many
WITH present AS (
    SELECT files.id, files.group_id, files.size_bytes, strpos(lower(files.name), lower(sqlc.arg('search')::text)) > 0 AS is_found
    FROM files
    WHERE files.completed_at IS NOT NULL
      AND (files.expires_at IS NULL OR files.expires_at > sqlc.arg('now')::timestamptz)
), entries AS (
    SELECT present.id, false AS is_group, present.size_bytes FROM present
    WHERE present.group_id IS NULL AND present.is_found
    UNION ALL
    SELECT file_groups.id, true AS is_group, sum(present.size_bytes)::bigint AS size_bytes FROM file_groups
    JOIN present ON present.group_id = file_groups.id
    GROUP BY file_groups.id
    HAVING bool_or(present.is_found) OR strpos(lower(file_groups.name), lower(sqlc.arg('search')::text)) > 0
)
SELECT entries.id, entries.is_group::boolean AS is_group, entries.size_bytes::bigint AS size_bytes FROM entries
WHERE entries.size_bytes < sqlc.arg('smaller_than')::bigint
   OR (entries.size_bytes = sqlc.arg('smaller_than')::bigint AND entries.id < sqlc.arg('before')::uuid)
ORDER BY entries.size_bytes DESC, entries.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListFilesByID :many
SELECT * FROM files WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ListGroupNames :many
SELECT id, key, name, expected_count FROM file_groups WHERE id = ANY(sqlc.arg('ids')::uuid[]);
