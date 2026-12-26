-- +goose Up
ALTER TABLE agent_sessions ADD COLUMN is_question boolean NOT NULL DEFAULT false;

CREATE INDEX agent_sessions_question_idx ON agent_sessions (updated_at) WHERE is_question;

-- +goose Down
DROP INDEX agent_sessions_question_idx;

ALTER TABLE agent_sessions DROP COLUMN is_question;
