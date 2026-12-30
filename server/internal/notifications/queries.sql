-- name: InsertNotifications :batchone
WITH claimed AS (
    INSERT INTO recent_notifications (fingerprint, posted_at, stored_at)
    VALUES (sqlc.arg('fingerprint')::bytea, sqlc.arg('posted_at')::timestamptz, sqlc.arg('created_at')::timestamptz)
    ON CONFLICT (fingerprint) DO UPDATE
    SET posted_at = excluded.posted_at, stored_at = excluded.stored_at
    WHERE recent_notifications.posted_at <= sqlc.arg('repeats_after')::timestamptz
       OR recent_notifications.posted_at >= sqlc.arg('repeats_before')::timestamptz
    RETURNING fingerprint
), source AS (
    INSERT INTO notification_sources (id, device_id, platform, app_id, app_name, channel_id, channel_name)
    SELECT
        notification_source_id(
            sqlc.arg('device_id')::text, sqlc.arg('platform')::text, sqlc.arg('app_id')::text, sqlc.arg('app_name')::text,
            sqlc.arg('channel_id')::text
        ),
        sqlc.arg('device_id')::text,
        sqlc.arg('platform')::text,
        sqlc.arg('app_id')::text,
        sqlc.arg('app_name')::text,
        sqlc.arg('channel_id')::text,
        sqlc.arg('channel_name')::text
    FROM claimed
    ON CONFLICT (id) DO UPDATE SET channel_name = excluded.channel_name
    WHERE excluded.channel_name NOT IN ('', notification_sources.channel_name)
), changed AS (
    UPDATE notifications
    SET source_id = notification_source_id(
            sqlc.arg('device_id')::text, sqlc.arg('platform')::text, sqlc.arg('app_id')::text, sqlc.arg('app_name')::text,
            sqlc.arg('channel_id')::text
        ),
        title = sqlc.arg('title')::text,
        body = sqlc.arg('body')::text,
        answerable = sqlc.arg('answerable')::boolean,
        buttons = sqlc.narg('buttons')::jsonb,
        dismissed_at = sqlc.narg('dismissed_at')::timestamptz
    FROM claimed
    WHERE sqlc.arg('is_update')::boolean AND notifications.id = (
        SELECT shown.id FROM notifications AS shown
        JOIN notification_sources AS shown_source ON shown_source.id = shown.source_id
        WHERE shown_source.device_id = sqlc.arg('device_id')::text
          AND shown.shown_as = sqlc.arg('shown_as')::text
          AND shown.shown_as <> ''
          AND shown.dismissed_at IS NULL
        ORDER BY shown.id DESC
        LIMIT 1
    )
    RETURNING notifications.id
), fresh AS (
    SELECT coalesce(sqlc.narg('id')::uuid, uuidv7()) AS id FROM claimed
), added AS (
INSERT INTO notifications (
    id, source_id, title, body, conversation, posted_at, created_at, shown_as, silent, dismissed_at, answerable, buttons, category, chat_id
)
SELECT
    fresh.id,
    notification_source_id(
        sqlc.arg('device_id')::text, sqlc.arg('platform')::text, sqlc.arg('app_id')::text, sqlc.arg('app_name')::text,
        sqlc.arg('channel_id')::text
    ),
    sqlc.arg('title')::text,
    sqlc.arg('body')::text,
    sqlc.arg('conversation')::text,
    sqlc.arg('shown_at')::timestamptz,
    sqlc.arg('created_at')::timestamptz,
    sqlc.arg('shown_as')::text,
    sqlc.arg('silent')::boolean,
    sqlc.narg('dismissed_at')::timestamptz,
    sqlc.arg('answerable')::boolean,
    sqlc.narg('buttons')::jsonb,
    nullif(sqlc.arg('category')::text, ''),
    CASE WHEN sqlc.arg('is_chat_line')::boolean THEN coalesce((
        SELECT open_line.chat_id FROM notifications AS open_line
        JOIN notification_sources AS open_source ON open_source.id = open_line.source_id
        WHERE open_source.device_id = sqlc.arg('device_id')::text
          AND open_line.shown_as = sqlc.arg('shown_as')::text
          AND open_line.shown_as <> ''
          AND open_line.chat_id IS NOT NULL
          AND open_line.dismissed_at IS NULL
        ORDER BY open_line.id DESC
        LIMIT 1
    ), fresh.id) END
FROM fresh
WHERE NOT EXISTS (SELECT 1 FROM changed)
RETURNING id
)
SELECT id FROM changed UNION ALL SELECT id FROM added;

-- name: DismissNotifications :many
WITH removed AS (
    SELECT
        unnest(sqlc.arg('shown_as')::text[]) AS shown_as,
        unnest(sqlc.arg('removed_at')::timestamptz[]) AS removed_at,
        nullif(unnest(sqlc.arg('endings')::text[]), '') AS ending
), dismissed AS (
    UPDATE notifications
    SET dismissed_at = coalesce(notifications.dismissed_at, removed.removed_at),
        ending = coalesce(notifications.ending, removed.ending)
    FROM removed, notification_sources, notifications AS earlier
    WHERE notification_sources.id = notifications.source_id
      AND earlier.id = notifications.id
      AND notification_sources.device_id = sqlc.arg('device_id')
      AND notifications.shown_as = removed.shown_as
      AND notifications.shown_as <> ''
      AND notifications.posted_at <= removed.removed_at
      AND (
        notifications.dismissed_at IS NULL
        OR (notifications.ending IS NULL AND removed.ending IS NOT NULL AND notifications.dismissed_at >= removed.removed_at)
      )
    RETURNING notifications.id, notifications.shown_as, notifications.silent, earlier.dismissed_at IS NULL AS was_shown
)
SELECT id, shown_as, silent FROM dismissed WHERE was_shown ORDER BY id;

-- name: OpenMirrorQueue :one
INSERT INTO mirror_queues (device_id, queue_id, last_received_at)
VALUES (sqlc.arg('device_id'), sqlc.arg('queue_id'), sqlc.arg('received_at'))
ON CONFLICT (device_id, queue_id) DO UPDATE
SET last_received_at = excluded.last_received_at
RETURNING last_sequence, left_out;

-- name: SettleMirrorQueue :exec
UPDATE mirror_queues
SET last_sequence = sqlc.arg('last_sequence'),
    waiting = sqlc.arg('waiting'),
    left_out = greatest(left_out, sqlc.arg('left_out')::bigint)
WHERE device_id = sqlc.arg('device_id') AND queue_id = sqlc.arg('queue_id');

-- name: ListRecentSightings :many
SELECT
    notifications.id,
    notifications.copy_of,
    notification_sources.device_id,
    notification_sources.platform,
    notification_sources.app_id,
    notifications.title,
    notifications.body,
    notifications.posted_at,
    notifications.silent
FROM notifications
JOIN notification_sources ON notification_sources.id = notifications.source_id
WHERE notifications.created_at >= sqlc.arg('stored_since')
ORDER BY notifications.created_at DESC, notifications.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: MarkCopies :exec
WITH wanted AS (
    SELECT unnest(sqlc.arg('copies')::uuid[]) AS id, unnest(sqlc.arg('originals')::uuid[]) AS original_id
), found AS (
    SELECT wanted.id, coalesce(originals.copy_of, wanted.original_id) AS original_id
    FROM wanted
    LEFT JOIN notifications AS originals ON originals.id = wanted.original_id
)
UPDATE notifications SET copy_of = found.original_id
FROM found
WHERE notifications.id = found.id
  AND notifications.id <> found.original_id
  AND NOT EXISTS (SELECT 1 FROM notifications AS copies WHERE copies.copy_of = notifications.id);

-- name: SaveSharers :exec
INSERT INTO notification_sharers (app, device_id, last_shared_at)
SELECT DISTINCT unnest(sqlc.arg('apps')::text[]), unnest(sqlc.arg('device_ids')::text[]), sqlc.arg('last_shared_at')::timestamptz
ON CONFLICT (app, device_id) DO UPDATE SET last_shared_at = excluded.last_shared_at;

-- name: ListSharers :many
SELECT * FROM notification_sharers WHERE last_shared_at > sqlc.arg('shared_since');

-- name: ForgetSharers :exec
DELETE FROM notification_sharers WHERE last_shared_at <= sqlc.arg('shared_before');

-- name: ForgetMirrorQueues :exec
DELETE FROM mirror_queues WHERE last_received_at < sqlc.arg('received_before');

-- name: LockNotificationSender :one
SELECT * FROM notification_senders WHERE device_id = $1 FOR UPDATE;

-- name: SaveNotificationSender :exec
INSERT INTO notification_senders (
    device_id, state, state_since, told_at, waiting, waiting_since,
    left_out, left_out_since, last_left_out_at, last_shown_at, last_heard_at, codes_hidden
)
VALUES (
    @device_id, @state, @state_since, @told_at, @waiting, @waiting_since,
    @left_out, @left_out_since, @last_left_out_at, @last_shown_at, @last_heard_at, @codes_hidden
)
ON CONFLICT (device_id) DO UPDATE
SET state = excluded.state,
    state_since = excluded.state_since,
    told_at = excluded.told_at,
    waiting = excluded.waiting,
    waiting_since = excluded.waiting_since,
    left_out = excluded.left_out,
    left_out_since = excluded.left_out_since,
    last_left_out_at = excluded.last_left_out_at,
    last_shown_at = excluded.last_shown_at,
    last_heard_at = excluded.last_heard_at,
    codes_hidden = excluded.codes_hidden;

-- name: ListNotificationSenders :many
SELECT * FROM notification_senders ORDER BY device_id;

-- name: ListSilentSenders :many
SELECT * FROM notification_senders
WHERE state = ANY(@states::text[]) AND told_at IS NULL AND state_since <= @silent_before
ORDER BY device_id;

-- name: MarkSenderTold :exec
UPDATE notification_senders SET told_at = @told_at::timestamptz WHERE device_id = @device_id;

-- name: ForgetNotificationSenders :exec
DELETE FROM notification_senders WHERE last_heard_at < @heard_before;

-- name: GetNotification :one
SELECT
    notifications.id,
    notification_sources.device_id,
    notification_sources.platform,
    notification_sources.app_id,
    notification_sources.app_name,
    notification_sources.channel_id,
    notification_sources.channel_name,
    notifications.title,
    notifications.body,
    notifications.conversation,
    notifications.posted_at,
    notifications.dismissed_at,
    notifications.silent,
    notifications.answerable,
    notifications.buttons,
    app_icons.app_name AS known_app_name,
    app_icons.icon_url,
    app_icons.recheck_at,
    notifications.copy_of,
    notifications.chat_id,
    (
        SELECT coalesce(jsonb_agg(jsonb_build_object(
            'id', others.id,
            'deviceId', other_sources.device_id,
            'appId', other_sources.app_id,
            'dismissedAt', others.dismissed_at,
            'silent', others.silent,
            'answerable', others.answerable,
            'buttons', others.buttons
        ) ORDER BY others.id), '[]')::jsonb
        FROM notifications AS others
        JOIN notification_sources AS other_sources ON other_sources.id = others.source_id
        WHERE others.id <> notifications.id
          AND (
            others.copy_of = notifications.id
            OR others.id = notifications.copy_of
            OR others.copy_of = notifications.copy_of
          )
    ) AS also_on
FROM notifications
JOIN notification_sources ON notification_sources.id = notifications.source_id
LEFT JOIN app_icons
    ON notification_sources.platform = 'android'
    AND app_icons.app_id = coalesce(sqlc.arg('aliases')::jsonb ->> lower(notification_sources.app_id), notification_sources.app_id)
WHERE notifications.id = sqlc.arg('id');

-- name: FindToAnswer :one
SELECT
    notification_sources.device_id,
    notifications.shown_as,
    notifications.title,
    notifications.conversation,
    notifications.dismissed_at,
    notifications.answerable,
    notifications.buttons
FROM notifications
JOIN notification_sources ON notification_sources.id = notifications.source_id
WHERE notifications.id = sqlc.arg('id');

-- name: NoteHandedOver :exec
INSERT INTO notification_answers (key, notification_id, device_id, handed_over_at)
SELECT
    unnest(sqlc.arg('keys')::text[]),
    unnest(sqlc.arg('notification_ids')::uuid[]),
    sqlc.arg('device_id'),
    sqlc.arg('at')
ON CONFLICT (key) DO UPDATE SET
    notification_id = excluded.notification_id,
    device_id = excluded.device_id,
    outcome = excluded.outcome,
    handed_over_at = excluded.handed_over_at;

-- name: FindHandedOver :one
SELECT
    notification_id,
    outcome
FROM notification_answers
WHERE key = sqlc.arg('key') AND handed_over_at > sqlc.arg('since');

-- name: EndHandedOver :one
WITH ended AS (
    UPDATE notification_answers
    SET outcome = sqlc.arg('outcome')
    WHERE key = sqlc.arg('key') AND device_id = sqlc.arg('device_id') AND outcome = 'unknown' AND handed_over_at > sqlc.arg('since')
    RETURNING notification_id, outcome
), answered AS (
    UPDATE notifications SET ending = 'answered'
    FROM ended
    WHERE notifications.id = ended.notification_id AND ended.outcome = 'done'
)
SELECT count(*) FROM ended;

-- name: ForgetHandedOver :exec
DELETE FROM notification_answers WHERE handed_over_at <= sqlc.arg('before');

-- name: ListChatLines :many
SELECT
    lines.id,
    lines.title,
    lines.body,
    lines.conversation,
    lines.posted_at
FROM notifications AS asked
JOIN notification_sources AS asked_source ON asked_source.id = asked.source_id
JOIN notifications AS lines ON lines.shown_as = asked.shown_as
JOIN notification_sources AS line_source ON line_source.id = lines.source_id
WHERE asked.id = sqlc.arg('id')
  AND line_source.device_id = asked_source.device_id
  AND line_source.platform = asked_source.platform
  AND line_source.app_id = asked_source.app_id
  AND lines.shown_as <> ''
  AND regexp_replace(lines.conversation, sqlc.arg('count_at_the_end')::text, '')
      = regexp_replace(asked.conversation, sqlc.arg('count_at_the_end')::text, '')
  AND (asked.conversation <> '' OR lines.title = asked.title)
ORDER BY lines.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListNotifications :many
SELECT
    notifications.id,
    notification_sources.device_id,
    notification_sources.platform,
    notification_sources.app_id,
    notification_sources.app_name,
    notification_sources.channel_id,
    notification_sources.channel_name,
    notifications.title,
    notifications.body,
    notifications.conversation,
    notifications.posted_at,
    notifications.dismissed_at,
    notifications.silent,
    notifications.answerable,
    notifications.buttons,
    app_icons.app_name AS known_app_name,
    app_icons.icon_url,
    app_icons.recheck_at,
    notifications.copy_of,
    notifications.chat_id,
    (
        SELECT coalesce(jsonb_agg(jsonb_build_object(
            'id', others.id,
            'deviceId', other_sources.device_id,
            'appId', other_sources.app_id,
            'dismissedAt', others.dismissed_at,
            'silent', others.silent,
            'answerable', others.answerable,
            'buttons', others.buttons
        ) ORDER BY others.id), '[]')::jsonb
        FROM notifications AS others
        JOIN notification_sources AS other_sources ON other_sources.id = others.source_id
        WHERE others.id <> notifications.id
          AND (
            others.copy_of = notifications.id
            OR others.id = notifications.copy_of
            OR others.copy_of = notifications.copy_of
          )
    ) AS also_on
FROM notifications
JOIN notification_sources ON notification_sources.id = notifications.source_id
LEFT JOIN app_icons
    ON notification_sources.platform = 'android'
    AND app_icons.app_id = coalesce(sqlc.arg('aliases')::jsonb ->> lower(notification_sources.app_id), notification_sources.app_id)
WHERE notifications.id < sqlc.arg('before')
  AND (cardinality(sqlc.arg('device_ids')::text[]) = 0 OR notification_sources.device_id = ANY(sqlc.arg('device_ids')::text[]))
  AND (sqlc.arg('platform')::text = '' OR notification_sources.platform = sqlc.arg('platform')::text)
  AND (
    sqlc.arg('app_id')::text = ''
    OR lower(notification_sources.app_id) = lower(sqlc.arg('app_id')::text)
    OR (notification_sources.platform = 'android' AND lower(notification_sources.app_id) = ANY(sqlc.arg('packages')::text[]))
  )
  AND (sqlc.narg('since')::timestamptz IS NULL OR notifications.posted_at >= sqlc.narg('since')::timestamptz)
  AND (sqlc.narg('until')::timestamptz IS NULL OR notifications.posted_at <= sqlc.narg('until')::timestamptz)
  AND (NOT sqlc.arg('only_open')::boolean OR notifications.dismissed_at IS NULL)
  AND (
    sqlc.arg('search')::text = ''
    OR lower((notifications.title || E'\n' || notifications.body || E'\n' || notifications.conversation) COLLATE "pg_c_utf8")
        LIKE '%' || lower(normalize(sqlc.arg('search')::text, NFC) COLLATE "pg_c_utf8") || '%'
    OR notifications.source_id IN (
      SELECT named.id FROM notification_sources AS named
      WHERE lower(normalize(named.app_id || E'\n' || named.app_name, NFC) COLLATE "pg_c_utf8")
          LIKE '%' || lower(normalize(sqlc.arg('search')::text, NFC) COLLATE "pg_c_utf8") || '%'
        OR (
          named.platform = 'android'
          AND named.app_name = ''
          AND lower(named.app_id) = ANY(sqlc.arg('named_packages')::text[])
        )
    )
  )
ORDER BY notifications.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: DeleteNotifications :many
DELETE FROM notifications WHERE id = ANY(sqlc.arg('ids')::uuid[]) RETURNING id;

-- name: ExpireNotifications :execrows
DELETE FROM notifications WHERE created_at < sqlc.arg('stored_before');

-- name: LockNotificationSources :exec
LOCK TABLE notification_sources IN SHARE ROW EXCLUSIVE MODE;

-- name: ForgetUnusedSources :exec
DELETE FROM notification_sources
WHERE NOT EXISTS (SELECT 1 FROM notifications WHERE notifications.source_id = notification_sources.id);

-- name: ForgetRecentNotifications :exec
DELETE FROM recent_notifications WHERE stored_at <= sqlc.arg('stored_before');

-- name: ListNotificationRules :many
SELECT * FROM every_notification_rule
WHERE id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListRulesForDevice :many
SELECT kind, pattern, channel_id, only_collects, with_text FROM every_notification_rule
WHERE device_id IS NULL OR device_id = sqlc.arg('device_id')::text;

-- name: ListAllRules :many
SELECT kind, pattern, channel_id, only_collects, with_text FROM every_notification_rule;

-- name: CreateFullRule :one
WITH gone AS (
    DELETE FROM notification_limited_rules
    WHERE kind = sqlc.arg('kind') AND lower(pattern) = lower(sqlc.arg('pattern')) AND channel_id = sqlc.arg('channel_id') AND with_text = ''
        AND device_id IS NOT DISTINCT FROM sqlc.narg('device_id')
    RETURNING id, created_at
)
INSERT INTO notification_rules (id, kind, pattern, channel_id, channel_name, device_id, created_at)
VALUES (
    coalesce((SELECT id FROM gone), uuidv7()), sqlc.arg('kind'), sqlc.arg('pattern'), sqlc.arg('channel_id'), sqlc.arg('channel_name'),
    sqlc.narg('device_id'), coalesce((SELECT created_at FROM gone), now())
)
ON CONFLICT DO NOTHING
RETURNING id, kind, pattern, channel_id, channel_name, device_id, created_at, false AS only_collects, ''::text AS with_text;

-- name: CreateLimitedRule :one
WITH gone AS (
    DELETE FROM notification_rules
    WHERE kind = sqlc.arg('kind') AND lower(pattern) = lower(sqlc.arg('pattern')) AND channel_id = sqlc.arg('channel_id') AND sqlc.arg('with_text')::text = ''
        AND device_id IS NOT DISTINCT FROM sqlc.narg('device_id')
    RETURNING id, created_at
)
INSERT INTO notification_limited_rules (id, kind, pattern, channel_id, channel_name, device_id, created_at, only_collects, with_text)
VALUES (
    coalesce((SELECT id FROM gone), uuidv7()), sqlc.arg('kind'), sqlc.arg('pattern'), sqlc.arg('channel_id'), sqlc.arg('channel_name'),
    sqlc.narg('device_id'), coalesce((SELECT created_at FROM gone), now()), sqlc.arg('only_collects'), sqlc.arg('with_text')
)
ON CONFLICT (kind, lower(pattern), channel_id, lower(with_text), device_id) DO UPDATE SET only_collects = excluded.only_collects
WHERE notification_limited_rules.only_collects <> excluded.only_collects
RETURNING id, kind, pattern, channel_id, channel_name, device_id, created_at, only_collects, with_text;

-- name: DeleteNotificationRule :one
WITH limited AS (
    DELETE FROM notification_limited_rules WHERE notification_limited_rules.id = sqlc.arg('id') RETURNING 1
), whole AS (
    DELETE FROM notification_rules WHERE notification_rules.id = sqlc.arg('id') RETURNING 1
)
SELECT (SELECT count(*) FROM limited) + (SELECT count(*) FROM whole) AS deleted;

-- name: FindAppsByName :many
SELECT app_id FROM app_icons
WHERE lower(normalize(app_name, NFC)) LIKE '%' || lower(normalize(sqlc.arg('search')::text, NFC)) || '%';

-- name: IsAppCurrent :one
SELECT EXISTS (
    SELECT 1 FROM app_icons WHERE app_id = sqlc.arg('app_id') AND recheck_at > sqlc.arg('now')
);

-- name: ListUncheckedApps :many
SELECT app_id FROM app_icons
WHERE publisher IS NULL AND recheck_at <= sqlc.arg('now')
ORDER BY app_id
LIMIT sqlc.arg('row_limit')::bigint;

-- name: SaveApp :exec
INSERT INTO app_icons (app_id, app_name, icon_url, category, publisher, recheck_at)
VALUES (sqlc.arg('app_id'), sqlc.arg('app_name'), sqlc.narg('icon_url'), sqlc.narg('category'), sqlc.narg('publisher'), sqlc.arg('recheck_at'))
ON CONFLICT (app_id) DO UPDATE
SET app_name = coalesce(nullif(excluded.app_name, ''), app_icons.app_name),
    icon_url = coalesce(excluded.icon_url, app_icons.icon_url),
    category = coalesce(nullif(excluded.category, ''), app_icons.category, excluded.category),
    publisher = coalesce(nullif(excluded.publisher, ''), app_icons.publisher, excluded.publisher),
    recheck_at = excluded.recheck_at;

-- name: NameApps :many
SELECT asked.app_id::text AS app_id, coalesce(seen.app_name, app_icons.app_name, '')::text AS app_name
FROM unnest(sqlc.arg('app_ids')::text[]) AS asked (app_id)
LEFT JOIN app_icons ON app_icons.app_id = asked.app_id
LEFT JOIN (
    SELECT DISTINCT ON (lower(notification_sources.app_id)) lower(notification_sources.app_id) AS app_id, notification_sources.app_name
    FROM notification_sources
    JOIN (
        SELECT notifications.source_id, max(notifications.posted_at) AS posted_at FROM notifications GROUP BY notifications.source_id
    ) AS newest ON newest.source_id = notification_sources.id
    WHERE notification_sources.app_name <> ''
    ORDER BY lower(notification_sources.app_id), newest.posted_at DESC
) AS seen ON seen.app_id = lower(asked.app_id);

-- name: ListTextsToSumUp :many
SELECT
    notification_sources.platform,
    notification_sources.app_id,
    coalesce(nullif(notification_sources.app_name, ''), app_icons.app_name, '')::text AS app_name,
    app_icons.category,
    app_icons.publisher,
    notifications.title,
    notifications.body,
    notifications.conversation,
    notifications.posted_at
FROM notifications
JOIN notification_sources ON notification_sources.id = notifications.source_id
LEFT JOIN app_icons
    ON notification_sources.platform = 'android'
    AND app_icons.app_id = coalesce(sqlc.arg('aliases')::jsonb ->> lower(notification_sources.app_id), notification_sources.app_id)
WHERE notifications.id = ANY(sqlc.arg('ids')::uuid[])
  AND notifications.dismissed_at IS NULL
  AND NOT notifications.silent
ORDER BY notifications.posted_at DESC, notifications.id DESC;

-- name: ListNotificationsForAgent :many
SELECT
    coalesce(notifications.copy_of, notifications.id)::uuid AS first_id,
    notification_sources.device_id,
    notification_sources.platform,
    notification_sources.app_id,
    coalesce(nullif(notification_sources.app_name, ''), app_icons.app_name, '')::text AS app_name,
    app_icons.category,
    app_icons.publisher,
    app_icons.recheck_at,
    notifications.title,
    notifications.body,
    notifications.conversation,
    notifications.posted_at
FROM notifications
JOIN notification_sources ON notification_sources.id = notifications.source_id
LEFT JOIN app_icons
    ON notification_sources.platform = 'android'
    AND app_icons.app_id = coalesce(sqlc.arg('aliases')::jsonb ->> lower(notification_sources.app_id), notification_sources.app_id)
WHERE notification_sources.device_id = ANY(sqlc.arg('device_ids')::text[])
  AND notifications.posted_at >= sqlc.arg('since')::timestamptz
  AND (sqlc.narg('before')::timestamptz IS NULL OR notifications.posted_at < sqlc.narg('before')::timestamptz)
  AND (
    sqlc.arg('app')::text = ''
    OR lower(normalize(notification_sources.app_id || E'\n' || notification_sources.app_name, NFC) COLLATE "pg_c_utf8")
        LIKE '%' || lower(normalize(sqlc.arg('app')::text, NFC) COLLATE "pg_c_utf8") || '%'
    OR (
      notification_sources.platform = 'android'
      AND notification_sources.app_name = ''
      AND lower(notification_sources.app_id) = ANY(sqlc.arg('named_packages')::text[])
    )
  )
ORDER BY notifications.posted_at DESC, notifications.id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListAppsToSumUp :many
SELECT DISTINCT
    notification_sources.platform,
    notification_sources.app_id,
    coalesce(nullif(notification_sources.app_name, ''), app_icons.app_name, '')::text AS app_name,
    app_icons.icon_url,
    app_icons.category,
    app_icons.publisher,
    app_icons.recheck_at
FROM notification_sources
LEFT JOIN app_icons
    ON notification_sources.platform = 'android'
    AND app_icons.app_id = coalesce(sqlc.arg('aliases')::jsonb ->> lower(notification_sources.app_id), notification_sources.app_id)
ORDER BY notification_sources.platform, notification_sources.app_id, 3 DESC;

-- name: ListSummaryChoices :many
SELECT * FROM notification_summary_apps;

-- name: ChooseForSummary :exec
INSERT INTO notification_summary_apps (platform, app_id, is_sent, changed_at)
VALUES (sqlc.arg('platform'), sqlc.arg('app_id'), sqlc.arg('is_sent'), sqlc.arg('changed_at'))
ON CONFLICT (platform, app_id) DO UPDATE SET is_sent = excluded.is_sent, changed_at = excluded.changed_at;

-- name: ClaimSummary :execrows
INSERT INTO notification_summaries (begun_at)
SELECT sqlc.arg('now')::timestamptz
WHERE (SELECT count(*) FROM notification_summaries WHERE begun_at > sqlc.arg('since')::timestamptz) < sqlc.arg('most')::bigint;

-- name: CountSummaries :one
SELECT count(*) FROM notification_summaries WHERE begun_at > sqlc.arg('since')::timestamptz;

-- name: ForgetSummaries :exec
DELETE FROM notification_summaries WHERE begun_at <= sqlc.arg('begun_before')::timestamptz;

-- name: MarkOpened :exec
UPDATE notifications SET ending = 'opened'
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND ending IS DISTINCT FROM 'answered' AND ending IS DISTINCT FROM 'opened';

-- name: KeepKind :exec
INSERT INTO notification_kept_kinds (platform, app_id, channel_id, with_text, kept_at)
VALUES (sqlc.arg('platform'), sqlc.arg('app_id'), sqlc.arg('channel_id'), sqlc.arg('with_text'), sqlc.arg('kept_at'))
ON CONFLICT DO NOTHING;

-- name: OfferKindAgain :exec
DELETE FROM notification_kept_kinds
WHERE platform = sqlc.arg('platform') AND app_id = sqlc.arg('app_id') AND channel_id = sqlc.arg('channel_id') AND with_text = sqlc.arg('with_text');

-- name: ListKeptTexts :many
SELECT platform, app_id, channel_id, with_text FROM notification_kept_kinds WHERE with_text <> '';

-- name: ListUnopenedKinds :many
WITH sources AS MATERIALIZED (
    SELECT
        id,
        device_id,
        platform,
        CASE platform WHEN 'android' THEN coalesce(sqlc.arg('aliases')::jsonb ->> lower(app_id), app_id) ELSE app_id END AS app_id,
        app_name,
        channel_id,
        channel_name
    FROM notification_sources
), numbered AS MATERIALIZED (
    SELECT id, platform, lower(app_id) AS app_key, channel_id, dense_rank() OVER (ORDER BY platform, lower(app_id), channel_id) AS kind
    FROM sources
), messages AS (
    SELECT
        numbered.kind,
        bool_or(NOT notifications.silent) AS rang,
        bool_or(notifications.ending IN ('opened', 'answered')) AS was_opened,
        bool_or(notifications.ending = 'swiped') AS was_swiped,
        bool_or(notifications.ending = 'by-app') AS was_taken,
        bool_or(notifications.chat_id IS NOT NULL OR notifications.category = ANY(sqlc.arg('never_offered')::text[])) AS is_kept_out
    FROM notifications
    JOIN numbered ON numbered.id = notifications.source_id
    WHERE notifications.posted_at >= sqlc.arg('since')::timestamptz
    GROUP BY numbered.kind, coalesce(notifications.copy_of, notifications.id)
), counted AS (
    SELECT
        kind,
        count(*) AS came,
        count(*) FILTER (WHERE rang) AS rang,
        count(*) FILTER (WHERE was_swiped) AS swiped,
        count(*) FILTER (WHERE was_taken AND was_swiped IS NOT TRUE) AS taken,
        count(*) FILTER (WHERE was_opened) AS opened
    FROM messages
    GROUP BY kind
    HAVING NOT coalesce(bool_or(is_kept_out), false)
        AND count(*) FILTER (WHERE (was_swiped OR was_taken) AND was_opened IS NOT TRUE) >= sqlc.arg('often')::bigint
), kinds AS (
    SELECT DISTINCT numbered.platform, numbered.app_key, numbered.channel_id, counted.*
    FROM counted
    JOIN numbered ON numbered.kind = counted.kind
    WHERE numbered.channel_id <> '' OR NOT EXISTS (
        SELECT 1 FROM numbered AS other
        WHERE other.platform = numbered.platform AND other.app_key = numbered.app_key AND other.channel_id <> ''
    )
)
SELECT
    kinds.platform,
    named.app_id::text AS app_id,
    coalesce(nullif(named.app_name, ''), app_icons.app_name, '')::text AS app_name,
    kinds.channel_id,
    named.channel_name::text AS channel_name,
    named.source_ids::bigint[] AS source_ids,
    named.device_ids::text[] AS device_ids,
    kinds.came,
    kinds.rang,
    kinds.swiped,
    kinds.taken,
    kinds.opened,
    app_icons.icon_url,
    app_icons.category,
    app_icons.publisher,
    app_icons.recheck_at
FROM kinds
JOIN LATERAL (
    SELECT
        min(sources.app_id) AS app_id,
        max(sources.app_name) AS app_name,
        max(sources.channel_name) AS channel_name,
        array_agg(sources.id) AS source_ids,
        array_agg(DISTINCT sources.device_id) AS device_ids
    FROM sources
    WHERE sources.platform = kinds.platform AND lower(sources.app_id) = kinds.app_key AND sources.channel_id = kinds.channel_id
) AS named ON true
LEFT JOIN app_icons ON kinds.platform = 'android' AND app_icons.app_id = named.app_id
WHERE NOT EXISTS (
    SELECT 1 FROM notification_kept_kinds AS kept
    WHERE kept.platform = kinds.platform AND kept.app_id = kinds.app_key AND kept.channel_id = kinds.channel_id
        AND kept.with_text = ''
)
ORDER BY kinds.rang DESC, kinds.came DESC, kinds.app_key, kinds.channel_id;

-- name: ListTextsOfKind :many
WITH of_kind AS MATERIALIZED (
    SELECT id, title, conversation, body FROM notifications
    WHERE source_id = ANY(sqlc.arg('source_ids')::bigint[]) AND posted_at >= sqlc.arg('since')::timestamptz
)
SELECT title, conversation, body FROM of_kind
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListMessagesOfKind :many
WITH of_kind AS MATERIALIZED (
    SELECT id, coalesce(copy_of, id) AS message, title, conversation, body, silent, ending FROM notifications
    WHERE source_id = ANY(sqlc.arg('source_ids')::bigint[]) AND posted_at >= sqlc.arg('since')::timestamptz
)
SELECT
    (array_agg(title ORDER BY id))[1]::text AS title,
    (array_agg(conversation ORDER BY id))[1]::text AS conversation,
    (array_agg(body ORDER BY id))[1]::text AS body,
    bool_or(NOT silent)::boolean AS rang,
    coalesce(bool_or(ending IN ('opened', 'answered')), false)::boolean AS was_opened,
    coalesce(bool_or(ending = 'swiped'), false)::boolean AS was_swiped,
    coalesce(bool_or(ending = 'by-app'), false)::boolean AS was_taken
FROM of_kind
GROUP BY message
ORDER BY was_opened DESC, message DESC
LIMIT sqlc.arg('row_limit')::bigint;
