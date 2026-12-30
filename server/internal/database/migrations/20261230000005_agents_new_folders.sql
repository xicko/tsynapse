-- +goose Up
ALTER TABLE agent_project_folders ADD COLUMN new_since timestamptz;

CREATE INDEX agent_project_folders_new_idx ON agent_project_folders (new_since) WHERE new_since IS NOT NULL;

UPDATE agent_project_folders AS folder SET new_since = project.created_at
FROM agent_projects AS project
WHERE project.id = folder.project_id AND project.title <> '' AND project.kind <> 'session' AND NOT folder.apart
    AND NOT EXISTS (SELECT 1 FROM agent_sessions AS session WHERE session.project_id = project.id);

-- +goose Down
DROP INDEX agent_project_folders_new_idx;

ALTER TABLE agent_project_folders DROP COLUMN new_since;
