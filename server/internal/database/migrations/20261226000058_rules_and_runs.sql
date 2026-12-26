-- +goose Up
CREATE TABLE rules (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    login text NOT NULL,
    name text NOT NULL,
    trigger jsonb NOT NULL,
    actions jsonb NOT NULL,
    most_per_hour integer NOT NULL,
    enabled boolean NOT NULL,
    last_ran_at timestamptz,
    created_at timestamptz NOT NULL
);

CREATE TABLE rule_runs (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    rule_id uuid NOT NULL REFERENCES rules ON DELETE CASCADE,
    state text NOT NULL,
    message text NOT NULL,
    at timestamptz NOT NULL,
    times integer NOT NULL DEFAULT 1
);

CREATE INDEX rule_runs_by_rule ON rule_runs (rule_id, id DESC);

-- +goose Down
DROP TABLE rule_runs;
DROP TABLE rules;
