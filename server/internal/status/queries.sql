-- name: MeasureDatabase :one
SELECT pg_database_size(current_database())::bigint AS size_bytes;

-- name: ListTables :many
SELECT pg_class.relname::text AS name, pg_total_relation_size(pg_class.oid::regclass)::bigint AS size_bytes
FROM pg_catalog.pg_class
JOIN pg_catalog.pg_namespace ON pg_namespace.oid = pg_class.relnamespace
WHERE pg_class.relkind = 'r' AND pg_namespace.nspname = current_schema()
ORDER BY size_bytes DESC, name;

-- name: MeasureChangeLog :one
SELECT coalesce(sum(size), 0)::bigint AS size_bytes FROM pg_catalog.pg_ls_waldir();

-- name: MeasureContents :one
SELECT (
    (SELECT coalesce(sum(received_bytes + coalesce(preview_bytes, 0)), 0) FROM files)
    + (SELECT coalesce(sum(size_bytes), 0) FROM agent_attachments)
)::bigint AS size_bytes;
