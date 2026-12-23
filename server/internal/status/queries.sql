-- name: MeasureDatabase :one
SELECT pg_database_size(current_database())::bigint AS size_bytes;

-- name: ListLargestTables :many
SELECT pg_class.relname::text AS name, pg_total_relation_size(pg_class.oid::regclass)::bigint AS size_bytes
FROM pg_catalog.pg_class
JOIN pg_catalog.pg_namespace ON pg_namespace.oid = pg_class.relnamespace
WHERE pg_class.relkind = 'r' AND pg_namespace.nspname = current_schema()
ORDER BY size_bytes DESC, name
LIMIT $1;
