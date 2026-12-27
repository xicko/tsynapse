-- +goose Up
ALTER TABLE file_groups ADD COLUMN arrived_files uuid[] NOT NULL DEFAULT '{}';

UPDATE file_groups SET arrived_files = present.files
FROM (
    SELECT group_id, array_agg(coalesce(left(encode(sha256(convert_to(idempotency_key, 'UTF8')), 'hex'), 32)::uuid, id)) AS files
    FROM files
    WHERE group_id IS NOT NULL AND completed_at IS NOT NULL
    GROUP BY group_id
) AS present
WHERE file_groups.id = present.group_id;

-- +goose Down
ALTER TABLE file_groups DROP COLUMN arrived_files;
