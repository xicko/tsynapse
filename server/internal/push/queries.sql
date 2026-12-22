-- name: ListPushTokens :many
SELECT device_id, provider, token FROM push_tokens ORDER BY device_id, provider;

-- name: LockPushTokens :exec
LOCK TABLE push_tokens IN SHARE ROW EXCLUSIVE MODE;

-- name: ReleasePushToken :exec
DELETE FROM push_tokens
WHERE provider = @provider AND token = @token AND device_id <> @device_id;

-- name: SavePushToken :exec
INSERT INTO push_tokens (device_id, provider, token)
VALUES (@device_id, @provider, @token)
ON CONFLICT (device_id, provider) DO UPDATE
SET token = excluded.token,
    updated_at = now();

-- name: DeletePushToken :exec
DELETE FROM push_tokens WHERE device_id = @device_id AND provider = @provider;
