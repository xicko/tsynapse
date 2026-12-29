-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN rewound int8multirange NOT NULL DEFAULT '{}';
ALTER TABLE agent_events
    ADD COLUMN begins boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE agent_events DROP COLUMN begins;
ALTER TABLE agent_sessions DROP COLUMN rewound;
