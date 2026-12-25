-- +goose Up
CREATE TABLE push_announced (
    key           text        PRIMARY KEY,
    id            uuid        NOT NULL UNIQUE,
    title         text        NOT NULL,
    body          text        NOT NULL,
    category      text        NOT NULL,
    data          jsonb       NOT NULL,
    except_device text        NOT NULL,
    announced_at  timestamptz NOT NULL,
    expires_at    timestamptz NOT NULL
);

-- +goose Down
DROP TABLE push_announced;
