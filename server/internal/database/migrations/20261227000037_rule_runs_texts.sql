-- +goose Up
ALTER TABLE rule_runs ADD COLUMN texts jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE rule_runs DROP COLUMN texts;
