-- name: IsReady :one
SELECT (to_regclass('tsync_imports') IS NOT NULL)::boolean;

-- name: LockImports :one
SELECT pg_try_advisory_lock(@key::bigint);

-- name: UnlockImports :one
SELECT pg_advisory_unlock(@key::bigint);

-- name: ListRecords :many
SELECT kind, source_id FROM tsync_imports;

-- name: CountRecords :many
SELECT tsync_imports.kind,
    count(*) FILTER (WHERE tsync_imports.outcome = 'imported') AS imported,
    count(*) FILTER (
        WHERE tsync_imports.outcome = 'imported'
          AND (tsync_imports.kind NOT IN ('block rules', 'jobs', 'files', 'notifications')
            OR coalesce(notification_rules.id, jobs.id, files.id, notifications.id) IS NOT NULL)
    ) AS kept,
    count(*) AS recorded
FROM tsync_imports
LEFT JOIN notification_rules
    ON tsync_imports.kind = 'block rules' AND notification_rules.id::text = tsync_imports.target_id
LEFT JOIN jobs
    ON tsync_imports.kind = 'jobs' AND jobs.id::text = tsync_imports.target_id
LEFT JOIN files
    ON tsync_imports.kind = 'files' AND files.id::text = tsync_imports.target_id
LEFT JOIN notifications
    ON tsync_imports.kind = 'notifications' AND notifications.id::text = tsync_imports.target_id
GROUP BY tsync_imports.kind;

-- name: ListDeviceIDs :many
SELECT id FROM devices WHERE removed_at IS NULL;

-- name: ReadSettings :one
SELECT alerts_enabled, wake_enabled FROM settings;

-- name: ListDeviceConfigs :many
SELECT device_id, battery_sync_enabled, alerts_enabled, mac_address, adb_port FROM device_configs;

-- name: ListRules :many
SELECT kind, lower(pattern)::text AS pattern, device_id FROM notification_rules;

-- name: ListJobs :many
SELECT name, kind, schedule, parameters FROM jobs;

-- name: ListNotificationsSince :many
SELECT notification_sources.device_id, lower(notification_sources.app_id)::text AS app_id, notifications.posted_at,
    left(notifications.title, 200)::text AS title, left(notifications.body, 200)::text AS body
FROM notifications
JOIN notification_sources ON notification_sources.id = notifications.source_id
WHERE notifications.created_at >= @since;

-- name: GetFileStoreID :one
SELECT id FROM file_store;

-- name: ImportSettings :one
WITH changed AS (
    UPDATE settings
    SET alerts_enabled = settings.alerts_enabled AND @alerts_enabled::boolean,
        wake_enabled = settings.wake_enabled AND @wake_enabled::boolean,
        updated_at = now()
    WHERE (settings.alerts_enabled AND NOT @alerts_enabled::boolean)
       OR (settings.wake_enabled AND NOT @wake_enabled::boolean)
    RETURNING id
)
INSERT INTO tsync_imports (kind, source_id, target_id, outcome)
SELECT @kind, @source_id, 'settings', CASE WHEN EXISTS (SELECT 1 FROM changed) THEN 'imported' ELSE 'present' END
RETURNING outcome;

-- name: ImportDeviceConfig :one
WITH device AS (
    SELECT id FROM devices WHERE id = @device_id AND removed_at IS NULL FOR NO KEY UPDATE
), changed AS (
    INSERT INTO device_configs (device_id, battery_sync_enabled, alerts_enabled, mac_address, adb_port)
    SELECT id, @battery_sync_enabled::boolean, @alerts_enabled::boolean, sqlc.narg('mac_address')::macaddr, sqlc.narg('adb_port')::integer
    FROM device
    WHERE NOT @battery_sync_enabled::boolean
       OR NOT @alerts_enabled::boolean
       OR sqlc.narg('mac_address')::macaddr IS NOT NULL
       OR sqlc.narg('adb_port')::integer IS NOT NULL
    ON CONFLICT (device_id) DO UPDATE
    SET battery_sync_enabled = device_configs.battery_sync_enabled AND excluded.battery_sync_enabled,
        alerts_enabled = device_configs.alerts_enabled AND excluded.alerts_enabled,
        mac_address = coalesce(device_configs.mac_address, excluded.mac_address),
        adb_port = coalesce(device_configs.adb_port, excluded.adb_port),
        updated_at = now()
    WHERE (device_configs.battery_sync_enabled AND NOT excluded.battery_sync_enabled)
       OR (device_configs.alerts_enabled AND NOT excluded.alerts_enabled)
       OR (device_configs.mac_address IS NULL AND excluded.mac_address IS NOT NULL)
       OR (device_configs.adb_port IS NULL AND excluded.adb_port IS NOT NULL)
    RETURNING device_id
)
INSERT INTO tsync_imports (kind, source_id, target_id, outcome)
SELECT @kind, @source_id, device.id, CASE WHEN EXISTS (SELECT 1 FROM changed) THEN 'imported' ELSE 'present' END
FROM device
RETURNING outcome;

-- name: ImportRule :one
WITH stored AS (
    INSERT INTO notification_rules (id, kind, pattern, device_id, created_at)
    VALUES (@id, @rule_kind, @pattern, sqlc.narg('device_id'), @created_at)
    ON CONFLICT DO NOTHING
    RETURNING id
)
INSERT INTO tsync_imports (kind, source_id, target_id, outcome)
SELECT @kind, @source_id, coalesce((SELECT id::text FROM stored), ''),
    CASE WHEN EXISTS (SELECT 1 FROM stored) THEN 'imported' ELSE 'present' END
RETURNING outcome;

-- name: ImportJob :execrows
WITH stored AS (
    INSERT INTO jobs (id, name, kind, schedule, time_zone, parameters, enabled, created_at)
    VALUES (@id, @name, @job_kind, @schedule, @time_zone, @parameters, false, @created_at)
    ON CONFLICT (name) WHERE kind <> 'agent_prompt' DO NOTHING
    RETURNING id
)
INSERT INTO tsync_imports (kind, source_id, target_id, outcome)
SELECT @kind, @source_id, id::text, 'imported' FROM stored;

-- name: RecordPresent :exec
INSERT INTO tsync_imports (kind, source_id, target_id, outcome) VALUES (@kind, @source_id, '', 'present');

-- name: ImportFile :exec
WITH stored AS (
    INSERT INTO files (id, device_id, name, media_type, size_bytes, received_bytes, sha256, expires_at, completed_at, created_at)
    VALUES (@id, @device_id, @name, @media_type, @size_bytes, @size_bytes, @sha256, sqlc.narg('expires_at'), @created_at::timestamptz, @created_at::timestamptz)
    RETURNING id
)
INSERT INTO tsync_imports (kind, source_id, target_id, outcome)
SELECT @kind, @source_id, id::text, 'imported' FROM stored;

-- name: FindFiles :many
SELECT id FROM files WHERE id = ANY(@ids::uuid[]);

-- name: ImportNotification :one
WITH present AS (
    SELECT 1 FROM notifications
    JOIN notification_sources ON notification_sources.id = notifications.source_id
    WHERE notifications.posted_at = @posted_at::timestamptz
      AND notification_sources.device_id = @device_id::text
      AND lower(notification_sources.app_id) = lower(@app_id::text)
      AND left(notifications.title, 200) = left(@title::text, 200)
      AND left(notifications.body, 200) = left(@body::text, 200)
), source AS (
    INSERT INTO notification_sources (id, device_id, platform, app_id, app_name)
    SELECT notification_source_id(@device_id::text, 'android', @app_id::text, ''), @device_id::text, 'android', @app_id::text, ''
    WHERE NOT EXISTS (SELECT 1 FROM present)
    ON CONFLICT (id) DO NOTHING
), stored AS (
    INSERT INTO notifications (id, source_id, title, body, conversation, posted_at, created_at)
    SELECT @id::uuid, notification_source_id(@device_id::text, 'android', @app_id::text, ''), @title::text, @body::text,
        @conversation::text, @posted_at::timestamptz, @created_at::timestamptz
    WHERE NOT EXISTS (SELECT 1 FROM present)
    RETURNING id
)
INSERT INTO tsync_imports (kind, source_id, target_id, outcome)
SELECT @kind, @source_id, coalesce((SELECT id::text FROM stored), ''),
    CASE WHEN EXISTS (SELECT 1 FROM stored) THEN 'imported' ELSE 'present' END
RETURNING outcome;
