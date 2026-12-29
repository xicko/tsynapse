-- +goose Up
ALTER TABLE agent_crew_notes DROP CONSTRAINT agent_crew_notes_kind_check;
ALTER TABLE agent_crew_notes ADD CONSTRAINT agent_crew_notes_kind_check
    CHECK (kind IN ('finished', 'unanswered', 'paused', 'stopped', 'failed', 'limit', 'message', 'sent', 'ended', 'allowance', 'queued', 'undelivered'));

-- +goose Down
DELETE FROM agent_crew_notes WHERE kind IN ('queued', 'undelivered');
ALTER TABLE agent_crew_notes DROP CONSTRAINT agent_crew_notes_kind_check;
ALTER TABLE agent_crew_notes ADD CONSTRAINT agent_crew_notes_kind_check
    CHECK (kind IN ('finished', 'unanswered', 'paused', 'stopped', 'failed', 'limit', 'message', 'sent', 'ended', 'allowance'));
