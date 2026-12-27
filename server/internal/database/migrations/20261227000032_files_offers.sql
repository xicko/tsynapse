-- +goose Up
CREATE TABLE file_offers (
    id uuid PRIMARY KEY,
    sender_id text NOT NULL,
    recipient_id text NOT NULL,
    transfer_key text NOT NULL,
    name text NOT NULL,
    media_type text NOT NULL,
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    sha256 bytea NOT NULL CHECK (octet_length(sha256) = 32),
    group_key text,
    group_name text,
    group_count integer,
    folder text NOT NULL DEFAULT '',
    port integer NOT NULL CHECK (port BETWEEN 1 AND 65535),
    fetch_key text,
    proof_key text,
    open_until timestamptz,
    taken_at timestamptz,
    problem text,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (sender_id, transfer_key),
    CHECK ((open_until IS NULL) = (fetch_key IS NULL) AND (open_until IS NULL) = (proof_key IS NULL)),
    CHECK ((group_key IS NULL) = (group_name IS NULL) AND (group_key IS NULL) = (group_count IS NULL))
);

CREATE INDEX file_offers_open ON file_offers (recipient_id, id) WHERE open_until IS NOT NULL;
CREATE INDEX file_offers_updated_at ON file_offers (updated_at);

-- +goose Down
DROP TABLE file_offers;
