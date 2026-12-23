-- name: ListPushTokens :many
SELECT device_id, token, accepts FROM push_tokens
WHERE provider = @provider
    AND device_id <> ALL (coalesce(@excluded_device_ids::text[], '{}'))
    AND (@only_device_id::text = '' OR device_id = @only_device_id)
    AND NOT EXISTS (
        SELECT 1 FROM devices
        WHERE devices.id = push_tokens.device_id AND devices.removed_at IS NOT NULL
    )
ORDER BY device_id;

-- name: LockPushTokens :exec
LOCK TABLE push_tokens IN SHARE ROW EXCLUSIVE MODE;

-- name: ReleasePushToken :exec
DELETE FROM push_tokens
WHERE provider = @provider AND token = @token AND device_id <> @device_id;

-- name: SavePushToken :exec
INSERT INTO push_tokens (device_id, provider, token, accepts)
VALUES (@device_id, @provider, @token, @accepts)
ON CONFLICT (device_id, provider) DO UPDATE
SET token = excluded.token,
    accepts = excluded.accepts,
    updated_at = now();

-- name: DeletePushToken :exec
DELETE FROM push_tokens WHERE device_id = @device_id AND provider = @provider;

-- name: ForgetPushToken :execrows
DELETE FROM push_tokens WHERE provider = @provider AND token = @token;
