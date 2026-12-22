-- name: ListNotificationRules :many
SELECT * FROM notification_rules WHERE id < sqlc.arg('before') ORDER BY id DESC LIMIT sqlc.arg('row_limit');
