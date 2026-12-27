-- +goose Up
CREATE TABLE agent_artifacts (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    session_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    identity text NOT NULL,
    kind text NOT NULL CHECK (kind IN ('page', 'document', 'picture', 'file')),
    title text NOT NULL,
    sequence bigint NOT NULL,
    left_at timestamptz NOT NULL,
    reviewed_at timestamptz,
    content_id uuid REFERENCES agent_attachments (id) ON DELETE SET NULL,
    sha256 text NOT NULL DEFAULT '',
    address text NOT NULL DEFAULT '',
    spellings text[] NOT NULL DEFAULT '{}',
    path text NOT NULL DEFAULT '',
    seal text NOT NULL DEFAULT '',
    recipient text NOT NULL DEFAULT '',
    UNIQUE (session_id, identity)
);

CREATE INDEX agent_artifacts_to_review_idx ON agent_artifacts (id DESC) WHERE reviewed_at IS NULL;

INSERT INTO agent_artifacts (session_id, identity, kind, title, sequence, left_at, reviewed_at, content_id, sha256, address, spellings)
SELECT old.session_id, old.identity, old.kind, old.title, old.sequence, old.left_at, now(), old.content_id, encode(old.sha256, 'hex'), old.address, array_remove(ARRAY[old.address], '')
FROM (
    SELECT DISTINCT ON (known.session_id, known.identity) known.*
    FROM (
        SELECT
            event.session_id,
            CASE WHEN event.kind = 'page' AND event.body <> 'Page' THEN 'title:' || event.body ELSE 'content:' || content.id END AS identity,
            event.kind,
            event.body AS title,
            event.sequence,
            event.at AS left_at,
            content.id AS content_id,
            content.sha256,
            '' AS address
        FROM agent_events AS event
        JOIN agent_attachments AS content ON content.id = event.attachments[1]
        WHERE event.kind IN ('page', 'picture') AND event.attachments <> '{}'
        UNION ALL
        SELECT
            page.session_id,
            'address:' || page.address,
            'page',
            page.title,
            coalesce((
                SELECT max(answer.sequence) FROM agent_events AS answer
                WHERE answer.session_id = page.session_id AND answer.kind = 'message' AND strpos(answer.body, page.address) > 0
            ), 0),
            page.created_at,
            page.id,
            content.sha256,
            page.address
        FROM agent_pages AS page
        JOIN agent_attachments AS content ON content.id = page.id
        WHERE page.address <> ''
    ) AS known
    ORDER BY known.session_id, known.identity, known.sequence DESC
) AS old
ORDER BY old.left_at, old.sequence;

-- +goose Down
DROP TABLE agent_artifacts;
