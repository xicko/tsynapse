-- name: ListPushTokens :many
SELECT device_id, provider, token FROM push_tokens ORDER BY device_id, provider;
