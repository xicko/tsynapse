-- +goose Up
ALTER TABLE agent_approvals
    ADD COLUMN repeatable boolean NOT NULL DEFAULT false,
    ADD COLUMN for_session boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE agent_approvals
    DROP COLUMN for_session,
    DROP COLUMN repeatable;
