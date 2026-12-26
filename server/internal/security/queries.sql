-- name: ListEvents :many
SELECT * FROM security_events
WHERE (last_at, id) < (@before_at::timestamptz, @before_id::uuid)
ORDER BY last_at DESC, id DESC
LIMIT @row_limit::bigint;

-- name: JoinEvent :execrows
UPDATE security_events
SET count = count + 1, last_at = @at, is_owed = is_owed OR (@is_owed AND told_at IS NULL)
WHERE id = (
    SELECT joined.id FROM security_events AS joined
    WHERE joined.kind = @kind
        AND joined.device_id = @device_id
        AND joined.other_device_id = @other_device_id
        AND joined.turned_off = @turned_off
        AND joined.first_at > @first_after
        AND joined.last_at > @first_after
    ORDER BY joined.first_at DESC
    LIMIT 1
);

-- name: InsertEvent :exec
INSERT INTO security_events (kind, device_id, device_name, other_device_id, other_name, first_at, last_at, is_owed, turned_off)
VALUES (@kind, @device_id, @device_name, @other_device_id, @other_name, @at, @at, @is_owed, @turned_off);

-- name: ListOwed :many
SELECT * FROM security_events WHERE is_owed ORDER BY last_at, id;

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
