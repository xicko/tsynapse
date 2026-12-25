-- +goose Up
CREATE TABLE agent_morning (
    only_row boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    told_on text NOT NULL
);

-- +goose Down
DROP TABLE agent_morning;
