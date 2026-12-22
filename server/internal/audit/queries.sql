-- name: ListAuditEntries :many
SELECT * FROM audit_entries WHERE id < sqlc.arg('before') ORDER BY id DESC LIMIT sqlc.arg('row_limit');
