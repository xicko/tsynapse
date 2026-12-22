-- +goose Up
CREATE TABLE files (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    device_id text NOT NULL,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 255),
    media_type text NOT NULL DEFAULT 'application/octet-stream',
    size_bytes bigint NOT NULL CHECK (size_bytes >= 0),
    received_bytes bigint NOT NULL DEFAULT 0 CHECK (received_bytes BETWEEN 0 AND size_bytes),
    sha256 bytea CHECK (octet_length(sha256) = 32),
    completed_at timestamptz,
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX files_completed_idx ON files (id DESC) WHERE completed_at IS NOT NULL;
CREATE INDEX files_expires_idx ON files (expires_at) WHERE expires_at IS NOT NULL;

-- +goose Down
DROP TABLE files;
