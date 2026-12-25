-- +goose Up
CREATE TABLE agent_skills_off (
    node_id text NOT NULL,
    skill text NOT NULL,
    PRIMARY KEY (node_id, skill),
    CHECK (skill <> '')
);

-- +goose Down
DROP TABLE agent_skills_off;
