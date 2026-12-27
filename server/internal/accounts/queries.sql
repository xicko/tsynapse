-- name: ListAccounts :many
SELECT * FROM agent_accounts ORDER BY provider, name, organization, id;

-- name: ListPlaces :many
SELECT * FROM agent_account_places ORDER BY provider, node_id;

-- name: SaveAccount :exec
INSERT INTO agent_accounts (id, provider, name, organization, plan, limits, credits, measured_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (id) DO UPDATE SET
    name = excluded.name,
    organization = excluded.organization,
    plan = excluded.plan,
    limits = excluded.limits,
    credits = excluded.credits,
    measured_at = excluded.measured_at
WHERE agent_accounts.measured_at <= excluded.measured_at;

-- name: FindAccountBefore :one
SELECT * FROM agent_accounts WHERE id = @id AND measured_at < @measured_at;

-- name: AddLimitUse :exec
INSERT INTO agent_limit_use AS known (account_id, name, at, points)
VALUES (@account_id, @name, @at, @points)
ON CONFLICT (account_id, name, at) DO UPDATE SET points = known.points + excluded.points;

-- name: ForgetOldLimitUse :exec
DELETE FROM agent_limit_use WHERE at < @kept_from;

-- name: SumLimitUse :many
SELECT
    account_id,
    name,
    width_bucket(at, @days::timestamptz[])::integer AS day,
    sum(points)::double precision AS points
FROM agent_limit_use
WHERE at >= @since
GROUP BY account_id, name, day
ORDER BY account_id, name, day;

-- name: SavePlace :exec
INSERT INTO agent_account_places (node_id, provider, account_id, state, problem, checked_at)
VALUES (sqlc.arg('node_id'), sqlc.arg('provider'), sqlc.narg('account_id'), sqlc.arg('state'), sqlc.arg('problem'), sqlc.arg('checked_at'))
ON CONFLICT (node_id, provider) DO UPDATE SET
    account_id = CASE WHEN sqlc.arg('keeps_account')::boolean THEN agent_account_places.account_id ELSE excluded.account_id END,
    state = excluded.state,
    problem = excluded.problem,
    checked_at = excluded.checked_at
WHERE agent_account_places.checked_at <= excluded.checked_at;

-- name: ForgetPlaces :exec
DELETE FROM agent_account_places
WHERE node_id = sqlc.arg('node_id') AND NOT provider = ANY(sqlc.arg('providers')::text[])
    OR checked_at < sqlc.arg('checked_before');

-- name: ForgetUnusedAccounts :exec
DELETE FROM agent_accounts
WHERE NOT EXISTS (SELECT 1 FROM agent_account_places WHERE agent_account_places.account_id = agent_accounts.id);
