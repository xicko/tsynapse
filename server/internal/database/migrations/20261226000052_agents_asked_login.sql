-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN asked_login text NOT NULL DEFAULT '',
    ADD COLUMN asked_tags text[] NOT NULL DEFAULT '{}';

UPDATE agent_sessions SET asked_login = devices.owner_login, asked_tags = devices.tags
FROM devices WHERE devices.id = agent_sessions.created_by;

UPDATE agent_sessions SET asked_login = latest.login, asked_tags = latest.tags
FROM (
    SELECT DISTINCT ON (session_id) session_id, login, tags FROM agent_messages
    WHERE status = 'delivered'
    ORDER BY session_id, created_at DESC, id DESC
) AS latest
WHERE latest.session_id = agent_sessions.id;

-- +goose Down
ALTER TABLE agent_sessions
    DROP COLUMN asked_tags,
    DROP COLUMN asked_login;
