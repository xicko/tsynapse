-- +goose Up
CREATE TABLE agent_projects (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    kind text NOT NULL CHECK (kind IN ('repository', 'folder', 'session')),
    name text NOT NULL,
    title text NOT NULL DEFAULT '',
    repository text NOT NULL DEFAULT '',
    hidden boolean NOT NULL DEFAULT false,
    manager_id uuid REFERENCES agent_sessions (id) ON DELETE SET NULL,
    manager_chosen boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX agent_projects_manager_idx ON agent_projects (manager_id);

CREATE TABLE agent_project_keys (
    key text PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES agent_projects (id) ON DELETE CASCADE
);

CREATE INDEX agent_project_keys_project_idx ON agent_project_keys (project_id);

CREATE TABLE agent_project_folders (
    node_id text NOT NULL,
    directory text NOT NULL,
    kind text NOT NULL CHECK (kind IN ('repository', 'folder', 'several', 'guessed')),
    project_id uuid REFERENCES agent_projects (id) ON DELETE CASCADE,
    main text NOT NULL DEFAULT '',
    apart boolean NOT NULL DEFAULT false,
    told_at timestamptz,
    PRIMARY KEY (node_id, directory)
);

CREATE INDEX agent_project_folders_project_idx ON agent_project_folders (project_id);

ALTER TABLE agent_sessions
    ADD COLUMN project_id uuid REFERENCES agent_projects (id) ON DELETE SET NULL,
    ADD COLUMN project_chosen boolean NOT NULL DEFAULT false,
    ADD COLUMN is_worker boolean NOT NULL DEFAULT false;

CREATE INDEX agent_sessions_project_idx ON agent_sessions (project_id, updated_at DESC);

-- +goose Down
DROP INDEX agent_sessions_project_idx;

ALTER TABLE agent_sessions
    DROP COLUMN is_worker,
    DROP COLUMN project_chosen,
    DROP COLUMN project_id;

DROP TABLE agent_project_folders;
DROP TABLE agent_project_keys;
DROP TABLE agent_projects;
