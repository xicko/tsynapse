-- +goose Up
ALTER TABLE agent_approval_rules
    ADD COLUMN project_id uuid REFERENCES agent_projects (id) ON DELETE CASCADE;

CREATE INDEX agent_approval_rules_project_idx ON agent_approval_rules (project_id) WHERE project_id IS NOT NULL;

ALTER TABLE agent_approvals
    ADD COLUMN worker jsonb;

CREATE INDEX agent_approvals_worker_idx ON agent_approvals ((worker ->> 'projectId'), created_at) WHERE worker IS NOT NULL;

CREATE TABLE agent_worker_starts (
    id          uuid        PRIMARY KEY,
    approval_id uuid        NOT NULL REFERENCES agent_approvals (id) ON DELETE CASCADE,
    provider    text        NOT NULL,
    wanted      jsonb       NOT NULL,
    created_at  timestamptz NOT NULL,
    outcome     text        NOT NULL DEFAULT '',
    settled_at  timestamptz,
    told_at     timestamptz
);

CREATE INDEX agent_worker_starts_approval_idx ON agent_worker_starts (approval_id);
CREATE INDEX agent_worker_starts_open_idx ON agent_worker_starts (id) WHERE told_at IS NULL;

ALTER TABLE agent_crew_notes DROP CONSTRAINT agent_crew_notes_kind_check;
ALTER TABLE agent_crew_notes ADD CONSTRAINT agent_crew_notes_kind_check
    CHECK (kind IN ('finished', 'unanswered', 'paused', 'stopped', 'failed', 'limit', 'message', 'sent', 'ended', 'allowance', 'queued', 'undelivered', 'begun'));

-- +goose Down
DELETE FROM agent_crew_notes WHERE kind = 'begun';
ALTER TABLE agent_crew_notes DROP CONSTRAINT agent_crew_notes_kind_check;
ALTER TABLE agent_crew_notes ADD CONSTRAINT agent_crew_notes_kind_check
    CHECK (kind IN ('finished', 'unanswered', 'paused', 'stopped', 'failed', 'limit', 'message', 'sent', 'ended', 'allowance', 'queued', 'undelivered'));

DROP TABLE agent_worker_starts;

DROP INDEX agent_approvals_worker_idx;
ALTER TABLE agent_approvals
    DROP COLUMN worker;

DELETE FROM agent_approval_rules WHERE project_id IS NOT NULL;
DROP INDEX agent_approval_rules_project_idx;
ALTER TABLE agent_approval_rules
    DROP COLUMN project_id;
