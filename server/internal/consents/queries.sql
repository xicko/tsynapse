-- name: IsConsentCounting :one
SELECT EXISTS (
    SELECT FROM consents
    WHERE device_id = @device_id AND login = @login AND digest = @digest
        AND lasts_seconds > 0 AND allowed AND expires_at > @now::timestamptz
        AND NOT EXISTS (
            SELECT FROM devices
            WHERE devices.id = consents.decided_by_id AND (devices.removed_at IS NOT NULL OR devices.access_taken_at IS NOT NULL)
        )
);

-- name: UseConsent :execrows
UPDATE consents SET used_at = @now::timestamptz
WHERE id = (
    SELECT id FROM consents AS given
    WHERE given.device_id = @device_id AND given.login = @login AND given.digest = @digest AND given.attempt = @attempt
        AND given.lasts_seconds = 0 AND given.allowed AND given.used_at IS NULL AND given.expires_at > @now
        AND NOT EXISTS (
            SELECT FROM devices
            WHERE devices.id = given.decided_by_id AND (devices.removed_at IS NOT NULL OR devices.access_taken_at IS NOT NULL)
        )
    ORDER BY given.created_at LIMIT 1
    FOR UPDATE SKIP LOCKED
);

-- name: FindOpenConsent :one
SELECT * FROM consents
WHERE device_id = @device_id AND login = @login AND digest = @digest AND expires_at > @now::timestamptz
    AND (allowed IS FALSE OR allowed IS NULL AND attempt = @attempt)
ORDER BY allowed IS FALSE DESC, created_at DESC LIMIT 1;

-- name: CountUnansweredConsents :one
SELECT count(*) FROM consents
WHERE device_id = @device_id AND created_at > @since::timestamptz AND allowed IS NOT TRUE;

-- name: LockConsentsOf :exec
SELECT pg_advisory_xact_lock(hashtextextended('consents:' || @device_id::text, 0));

-- name: CreateConsent :one
INSERT INTO consents (login, device_id, device_name, digest, says, detail, lasts_seconds, only_phone, attempt, created_at, pushed_at, expires_at)
VALUES (@login, @device_id, @device_name, @digest, @says, @detail, @lasts_seconds, @only_phone, @attempt, @created_at, @created_at, @expires_at)
RETURNING *;

-- name: NotePushedConsent :execrows
UPDATE consents SET pushed_at = @now::timestamptz WHERE id = @id AND pushed_at <= @before::timestamptz;

-- name: GetConsent :one
SELECT * FROM consents WHERE id = @id AND login = @login;

-- name: ListOpenConsents :many
SELECT * FROM consents
WHERE login = @login AND (allowed IS NULL OR allowed AND lasts_seconds > 0) AND expires_at > @now::timestamptz
    AND NOT EXISTS (
        SELECT FROM devices
        WHERE devices.id = consents.decided_by_id AND (devices.removed_at IS NOT NULL OR devices.access_taken_at IS NOT NULL)
    )
ORDER BY created_at DESC;

-- name: DecideConsent :one
UPDATE consents SET allowed = @allowed::boolean, decided_by = @decided_by, decided_by_id = @decided_by_id, expires_at = @expires_at
WHERE id = @id AND login = @login AND allowed IS NULL AND expires_at > @now::timestamptz
RETURNING *;

-- name: EndConsent :execrows
UPDATE consents SET expires_at = @now::timestamptz
WHERE id = @id AND login = @login AND allowed AND lasts_seconds > 0 AND expires_at > @now;

-- name: ForgetConsents :exec
DELETE FROM consents WHERE created_at < @before::timestamptz;
