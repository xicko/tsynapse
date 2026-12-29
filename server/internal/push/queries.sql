-- name: ListPushTokens :many
SELECT device_id, provider, token, accepts, address, mirrored, seal_key FROM push_tokens
WHERE provider = ANY (@providers::text[])
    AND device_id <> ALL (coalesce(@excluded_device_ids::text[], '{}'))
    AND (@only_device_id::text = '' OR device_id = @only_device_id)
    AND (shows_work OR NOT @only_showing_work::boolean)
    AND NOT EXISTS (
        SELECT 1 FROM devices
        WHERE devices.id = push_tokens.device_id
            AND (devices.removed_at IS NOT NULL OR devices.access_taken_at IS NOT NULL AND NOT @also_without_access::boolean)
    )
ORDER BY device_id, provider;

-- name: LockPushTokens :exec
LOCK TABLE push_tokens IN SHARE ROW EXCLUSIVE MODE;

-- name: ReleasePushToken :exec
DELETE FROM push_tokens
WHERE provider = @provider AND token = @token AND device_id <> @device_id;

-- name: SavePushToken :exec
INSERT INTO push_tokens (device_id, provider, token, accepts, address, shows_work, seal_key)
VALUES (@device_id, @provider, @token, @accepts, @address, @shows_work, @seal_key)
ON CONFLICT (device_id, provider) DO UPDATE
SET token = excluded.token,
    accepts = excluded.accepts,
    address = excluded.address,
    shows_work = excluded.shows_work,
    seal_key = excluded.seal_key,
    updated_at = now();

-- name: ChoosePushMirrored :execrows
UPDATE push_tokens SET mirrored = @mirrored, updated_at = now()
WHERE device_id = @device_id AND provider = @provider;

-- name: DeletePushToken :exec
DELETE FROM push_tokens WHERE device_id = @device_id AND provider = @provider;

-- name: ForgetPushToken :execrows
DELETE FROM push_tokens WHERE provider = @provider AND token = @token;

-- name: KeepPushMessage :exec
INSERT INTO push_kept (id, provider, device_id, content, expires_at)
VALUES (@id, @provider, @device_id, @content, @expires_at)
ON CONFLICT DO NOTHING;

-- name: TakeKeptPushMessages :many
WITH taken AS (
    DELETE FROM push_kept RETURNING *
)
SELECT id, provider, device_id, content, expires_at FROM taken
ORDER BY id, provider, device_id;

-- name: SaveWithdrawnMessages :exec
INSERT INTO push_withdrawn (key, withdrawn_at)
SELECT DISTINCT unnest(@keys::text[]), @withdrawn_at::timestamptz
ON CONFLICT (key) DO UPDATE
SET id = uuidv7(),
    withdrawn_at = excluded.withdrawn_at;

-- name: ForgetWithdrawnMessages :exec
DELETE FROM push_withdrawn WHERE withdrawn_at < @before;

-- name: ListWithdrawnMessages :many
SELECT * FROM push_withdrawn
WHERE id < @before
ORDER BY id DESC
LIMIT @row_limit::bigint;

-- name: SaveAnnouncement :exec
INSERT INTO push_announced (key, id, title, body, texts, category, data, except_device, only_device, announced_at, expires_at)
VALUES (@key, @id, @title, @body, @texts, @category, @data, @except_device, @only_device, @announced_at, @expires_at)
ON CONFLICT (key) DO UPDATE
SET id = excluded.id,
    title = excluded.title,
    body = excluded.body,
    texts = excluded.texts,
    category = excluded.category,
    data = excluded.data,
    except_device = excluded.except_device,
    only_device = excluded.only_device,
    announced_at = excluded.announced_at,
    expires_at = excluded.expires_at;

-- name: DeleteAnnouncements :exec
DELETE FROM push_announced WHERE key = ANY(@keys::text[]) OR expires_at <= @now;

-- name: ListAnnouncements :many
SELECT * FROM push_announced
WHERE id < @before
  AND except_device <> @device_id
  AND only_device IN ('', @device_id)
  AND expires_at > @now
ORDER BY id DESC
LIMIT @row_limit::bigint;

-- name: NotePushComputer :exec
INSERT INTO push_computers (device_id, read_at)
VALUES (@device_id, @read_at)
ON CONFLICT (device_id) DO UPDATE
SET read_at = excluded.read_at
WHERE push_computers.read_at < @before;

-- name: ListPushComputers :many
SELECT device_id, read_at FROM push_computers
WHERE read_at >= @since
    AND NOT EXISTS (
        SELECT 1 FROM devices
        WHERE devices.id = push_computers.device_id AND devices.removed_at IS NOT NULL
    )
ORDER BY device_id;
