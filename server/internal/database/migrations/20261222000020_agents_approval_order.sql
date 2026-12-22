-- +goose Up
DROP INDEX agent_approvals_pending_idx;

CREATE INDEX agent_approvals_newest_idx ON agent_approvals (created_at DESC, id DESC);

CREATE INDEX agent_approvals_pending_idx ON agent_approvals (created_at DESC, id DESC) WHERE status = 'pending';

-- +goose Down
DROP INDEX agent_approvals_pending_idx;
DROP INDEX agent_approvals_newest_idx;

CREATE INDEX agent_approvals_pending_idx ON agent_approvals (id DESC) WHERE status = 'pending';
