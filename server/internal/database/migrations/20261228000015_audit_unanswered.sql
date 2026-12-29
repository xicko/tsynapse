-- +goose Up
ALTER TABLE audit_entries DROP CONSTRAINT audit_entries_outcome_check;
ALTER TABLE audit_entries ADD CONSTRAINT audit_entries_outcome_check CHECK (outcome IN ('succeeded', 'failed', 'refused', 'unanswered'));

-- +goose Down
ALTER TABLE audit_entries DROP CONSTRAINT audit_entries_outcome_check;
UPDATE audit_entries SET outcome = 'failed' WHERE outcome = 'unanswered';
ALTER TABLE audit_entries ADD CONSTRAINT audit_entries_outcome_check CHECK (outcome IN ('succeeded', 'failed', 'refused'));
