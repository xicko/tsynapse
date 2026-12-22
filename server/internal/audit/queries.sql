-- name: InsertAuditEntry :exec
INSERT INTO audit_entries (at, actor_login, actor_device_id, action, target, outcome)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: ListAuditEntries :many
SELECT * FROM audit_entries
WHERE id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ExpireAuditEntries :execrows
DELETE FROM audit_entries WHERE at < sqlc.arg('recorded_before');
