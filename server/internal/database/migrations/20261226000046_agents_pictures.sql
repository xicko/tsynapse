-- +goose Up
ALTER TABLE agent_events DROP CONSTRAINT agent_events_kind_check;
ALTER TABLE agent_events
    ADD CONSTRAINT agent_events_kind_check CHECK (kind IN ('prompt', 'message', 'tool', 'result', 'state', 'error', 'page', 'picture'));

-- +goose Down
DELETE FROM agent_events WHERE kind = 'picture';
ALTER TABLE agent_events DROP CONSTRAINT agent_events_kind_check;
ALTER TABLE agent_events
    ADD CONSTRAINT agent_events_kind_check CHECK (kind IN ('prompt', 'message', 'tool', 'result', 'state', 'error', 'page'));
