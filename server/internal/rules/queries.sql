-- name: ListRules :many
SELECT * FROM rules
WHERE login = sqlc.arg('login') AND id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: GetRule :one
SELECT * FROM rules WHERE id = $1 AND login = $2;

-- name: ListRulesFor :many
SELECT * FROM rules
WHERE enabled
  AND trigger ->> 'kind' = sqlc.arg('kind')::text
  AND coalesce(trigger ->> 'deviceId', sqlc.arg('device_id')::text) = sqlc.arg('device_id')::text
ORDER BY id;

-- name: CreateRule :one
INSERT INTO rules (login, name, trigger, actions, most_per_hour, enabled, created_at)
SELECT sqlc.arg('login'), sqlc.arg('name'), sqlc.arg('trigger'), sqlc.arg('actions'), sqlc.arg('most_per_hour'), sqlc.arg('enabled'), sqlc.arg('created_at')
WHERE (SELECT count(*) FROM rules WHERE rules.login = sqlc.arg('login')) < sqlc.arg('most_rules')::bigint
RETURNING *;

-- name: ChangeRule :one
UPDATE rules
SET name = coalesce(sqlc.narg('name'), name),
    trigger = coalesce(sqlc.narg('trigger'), trigger),
    actions = coalesce(sqlc.narg('actions'), actions),
    most_per_hour = coalesce(sqlc.narg('most_per_hour'), most_per_hour),
    enabled = coalesce(sqlc.narg('enabled'), enabled)
WHERE id = sqlc.arg('id') AND login = sqlc.arg('login')
RETURNING *;

-- name: DeleteRule :execrows
DELETE FROM rules WHERE id = $1 AND login = $2;

-- name: NoteRan :exec
UPDATE rules SET last_ran_at = sqlc.arg('at')::timestamptz WHERE id = sqlc.arg('id');

-- name: ListRuns :many
SELECT * FROM rule_runs
WHERE rule_id = sqlc.arg('rule_id') AND id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListNewestRuns :many
SELECT DISTINCT ON (rule_id) * FROM rule_runs
WHERE rule_id = ANY(sqlc.arg('rule_ids')::uuid[])
ORDER BY rule_id, id DESC;

-- name: CountRunsSince :one
SELECT count(*) FROM rule_runs
WHERE rule_id = sqlc.arg('rule_id') AND state <> 'skipped' AND at > sqlc.arg('since')::timestamptz;

-- name: SkipAgain :execrows
UPDATE rule_runs SET at = sqlc.arg('at')::timestamptz, times = times + 1, texts = sqlc.arg('texts')
WHERE id = (SELECT newest.id FROM rule_runs newest WHERE newest.rule_id = sqlc.arg('rule_id') ORDER BY newest.id DESC LIMIT 1)
  AND rule_runs.state = 'skipped' AND rule_runs.message = sqlc.arg('message');

-- name: AddRun :exec
INSERT INTO rule_runs (rule_id, state, message, texts, at)
SELECT rules.id, sqlc.arg('state')::text, sqlc.arg('message')::text, sqlc.arg('texts'), sqlc.arg('at')::timestamptz
FROM rules WHERE rules.id = sqlc.arg('rule_id');

-- name: ForgetRuns :exec
DELETE FROM rule_runs
WHERE rule_runs.rule_id = sqlc.arg('rule_id') AND rule_runs.at <= sqlc.arg('before')::timestamptz
  AND rule_runs.id NOT IN (
    SELECT newest.id FROM rule_runs newest WHERE newest.rule_id = sqlc.arg('rule_id') ORDER BY newest.id DESC LIMIT sqlc.arg('kept')::bigint
  );
