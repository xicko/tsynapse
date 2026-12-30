-- name: ListColumns :many
SELECT class.relname::text AS table_name, attribute.attname::text AS column_name
FROM pg_catalog.pg_class class
JOIN pg_catalog.pg_namespace namespace ON namespace.oid = class.relnamespace
JOIN pg_catalog.pg_attribute attribute ON attribute.attrelid = class.oid
WHERE namespace.nspname = 'public'
    AND class.relkind = 'r'
    AND class.relname NOT IN ('goose_db_version', 'breaking_migrations')
    AND attribute.attnum > 0
    AND NOT attribute.attisdropped
    AND attribute.attgenerated = ''
ORDER BY class.relname, attribute.attnum;

-- name: ListReferences :many
SELECT source.relname::text AS source, target.relname::text AS target
FROM pg_catalog.pg_constraint reference
JOIN pg_catalog.pg_class source ON source.oid = reference.conrelid
JOIN pg_catalog.pg_class target ON target.oid = reference.confrelid
WHERE reference.contype = 'f'
ORDER BY source.relname, target.relname;

-- name: CountOtherClients :one
SELECT count(*)
FROM pg_catalog.pg_stat_activity activity
WHERE activity.datname = current_database()
    AND activity.pid <> pg_backend_pid()
    AND activity.backend_type = 'client backend';

-- name: ListContents :many
SELECT id, received_bytes, sha256, (completed_at IS NOT NULL)::boolean AS completed, false::boolean AS is_preview FROM files ORDER BY id;

-- name: ListAttachments :many
SELECT id, size_bytes AS received_bytes, sha256, true::boolean AS completed, false::boolean AS is_preview FROM agent_attachments ORDER BY id;

-- name: ListPreviews :many
SELECT preview_id::uuid AS id, preview_bytes::bigint AS received_bytes, preview_sha256 AS sha256, true::boolean AS completed, true::boolean AS is_preview
FROM files WHERE preview_id IS NOT NULL ORDER BY preview_id;

-- name: ListUnfinished :many
SELECT id FROM files WHERE completed_at IS NULL ORDER BY id;

-- name: ListNames :many
SELECT name FROM files WHERE id = ANY(sqlc.arg('ids')::uuid[]) ORDER BY name;

-- name: ListAttachmentNames :many
SELECT name FROM agent_attachments WHERE id = ANY(sqlc.arg('ids')::uuid[]) ORDER BY name;

-- name: MeasureDatabase :one
SELECT pg_database_size(current_database())::bigint;

-- name: GetFileStoreID :one
SELECT id FROM file_store;

-- name: MeasureDatabaseNamed :one
SELECT pg_database_size(sqlc.arg('name')::text::name)::bigint;

-- name: ListLooseIndexes :many
SELECT pg_catalog.pg_get_indexdef(index.indexrelid)::text
FROM pg_catalog.pg_index index
WHERE index.indexrelid = to_regclass(sqlc.arg('name')::text)
    AND NOT EXISTS (SELECT FROM pg_catalog.pg_constraint rule WHERE rule.conindid = index.indexrelid AND rule.contype IN ('p', 'u', 'x'));

-- name: NoteRestore :exec
UPDATE backup_settings SET restored_at = sqlc.arg('now')::timestamptz, restored_from = sqlc.arg('saved_at')::timestamptz;

-- name: TakeBackCommands :execrows
UPDATE jobs SET allowed_at = NULL, allowed_by = '' WHERE kind = 'command' AND allowed_at IS NOT NULL;

-- name: TurnOffApprovalRules :execrows
UPDATE agent_approval_rules SET off_since = sqlc.arg('now')::timestamptz WHERE off_since IS NULL;

-- name: ForgetKeptApprovals :exec
UPDATE agent_approvals SET kept_answer = NULL WHERE kept_answer ->> 'decision' = 'allow';

-- name: ForgetConsents :exec
DELETE FROM consents WHERE allowed;

-- name: LetOnlyPhonesApprove :exec
UPDATE settings SET computers_approve = false WHERE computers_approve;

-- name: ListTrusted :many
SELECT nodes.name, array_agg(node_grants.capability ORDER BY node_grants.capability)::text[] AS capabilities
FROM node_grants JOIN nodes ON nodes.id = node_grants.node_id
WHERE nodes.removed_at IS NULL
GROUP BY nodes.id, nodes.name
ORDER BY nodes.name;

-- name: ListPhonesOfAgents :many
SELECT devices.name FROM test_phones JOIN devices ON devices.id = test_phones.device_id ORDER BY devices.name;

-- name: ListWithoutAccess :many
SELECT id, name, hostname, os, owner_login, addresses, tags, uses_hub, removed_at, access_taken_at, access_taken_by
FROM devices WHERE access_taken_at IS NOT NULL ORDER BY name, id;

-- name: KeepAccessTaken :exec
INSERT INTO devices (id, name, hostname, os, owner_login, addresses, tags, online, uses_hub, removed_at, access_taken_at, access_taken_by)
VALUES (@id, @name, @hostname, @os, @owner_login, @addresses, @tags, false, @uses_hub, @removed_at, @access_taken_at, @access_taken_by)
ON CONFLICT (id) DO UPDATE SET
    uses_hub = devices.uses_hub OR excluded.uses_hub,
    access_taken_at = excluded.access_taken_at,
    access_taken_by = excluded.access_taken_by;
