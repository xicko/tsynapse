-- name: ListEvents :many
SELECT * FROM security_events
WHERE (last_at, id) < (@before_at::timestamptz, @before_id::uuid)
ORDER BY last_at DESC, id DESC
LIMIT @row_limit::bigint;

-- name: FindEventNear :one
SELECT id FROM security_events
WHERE kind = @kind
    AND device_id = @device_id
    AND service = @service
    AND (@any_source::boolean OR (other_device_id = @other_device_id AND address = @address))
    AND turned_off = @turned_off
    AND first_at > @day_before
    AND last_at > @day_before
    AND last_at < @day_after
ORDER BY last_at DESC, id DESC
LIMIT 1;

-- name: CountAddressesNear :one
SELECT count(*) FROM (
    SELECT 1 FROM security_events
    WHERE kind = @kind
        AND device_id = @device_id
        AND other_device_id = ''
        AND address NOT IN ('', @besides)
        AND last_at > @day_before
        AND first_at < @day_after
    LIMIT @most
) AS near;

-- name: CountAgain :exec
UPDATE security_events
SET other_device_id = CASE WHEN other_device_id = @other_device_id AND address = @address THEN other_device_id ELSE '' END,
    other_name = CASE WHEN other_device_id = @other_device_id AND address = @address THEN other_name ELSE '' END,
    address = CASE WHEN other_device_id = @other_device_id AND address = @address THEN address ELSE '' END,
    count = count + @added::bigint,
    first_at = least(first_at, @first_at),
    last_at = greatest(last_at, @at),
    is_owed = is_owed OR (@is_owed AND told_at IS NULL AND count + @added::bigint > @more_than)
WHERE id = @id;

-- name: InsertEvent :exec
INSERT INTO security_events (kind, device_id, device_name, other_device_id, other_name, service, address, count, first_at, last_at, is_owed, turned_off)
VALUES (@kind, @device_id, @device_name, @other_device_id, @other_name, @service, @address, @count, @first_at, @at, @is_owed, @turned_off);

-- name: ListOwed :many
SELECT * FROM security_events WHERE is_owed ORDER BY last_at, id;

-- name: CountMessagesSince :one
SELECT count(DISTINCT told_at) FROM security_events
WHERE device_id = @device_id AND kind = @kind AND told_at > @since::timestamptz;

-- name: LeaveUntold :exec
UPDATE security_events SET is_owed = false WHERE id = ANY(@ids::uuid[]);

-- name: MarkTold :exec
UPDATE security_events SET told_at = @told_at::timestamptz, is_owed = false WHERE id = ANY(@ids::uuid[]);

-- name: ForgetOwed :exec
UPDATE security_events SET is_owed = false WHERE kind = @kind AND is_owed;

-- name: ExpireEvents :execrows
DELETE FROM security_events WHERE last_at < @last_before;

-- name: ListChoices :many
SELECT kind, choice FROM security_choices;

-- name: StoreChoice :exec
INSERT INTO security_choices (kind, choice, chosen_at) VALUES (@kind, @choice, @chosen_at)
ON CONFLICT (kind) DO UPDATE SET choice = excluded.choice, chosen_at = excluded.chosen_at;

-- name: ListKnownLogins :many
SELECT at, address, service FROM security_logins WHERE device_id = @device_id AND at = ANY(@ats::timestamptz[]);

-- name: RememberLogins :exec
INSERT INTO security_logins (device_id, at, address, service, noted_at)
SELECT @device_id, unnest(@ats::timestamptz[]), unnest(@addresses::text[]), unnest(@services::text[]), @noted_at
ON CONFLICT DO NOTHING;

-- name: ForgetLoginsBeyond :exec
DELETE FROM security_logins
WHERE security_logins.device_id = @device_id
    AND security_logins.service = ANY(@services::text[])
    AND security_logins.at <= (
        SELECT kept.at FROM security_logins AS kept
        WHERE kept.device_id = @device_id AND kept.service = ANY(@services::text[])
        ORDER BY kept.at DESC OFFSET @most LIMIT 1
    );

-- name: ExpireLogins :exec
DELETE FROM security_logins WHERE noted_at < @noted_before;

-- name: StoreLoginKeys :exec
INSERT INTO security_login_keys (device_id, fingerprint, first_heard_at, heard_at)
SELECT @device_id, unnest(@fingerprints::text[]), @heard_at, @heard_at
ON CONFLICT (device_id, fingerprint) DO UPDATE SET heard_at = excluded.heard_at;

-- name: ForgetOtherLoginKeys :exec
DELETE FROM security_login_keys WHERE device_id = @device_id AND fingerprint <> ALL(@fingerprints::text[]);

-- name: ListHoldersOfKey :many
SELECT device_id, used_at FROM security_login_keys WHERE fingerprint = @fingerprint ORDER BY first_heard_at, device_id;

-- name: MarkKeyUsed :exec
UPDATE security_login_keys SET used_at = @used_at::timestamptz
WHERE device_id = @device_id AND fingerprint = @fingerprint AND used_at IS NULL;

-- name: ExpireLoginKeys :exec
DELETE FROM security_login_keys WHERE heard_at < @heard_before;
