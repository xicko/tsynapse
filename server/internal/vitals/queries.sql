-- name: SaveMinute :exec
INSERT INTO device_vitals (device_id, minute, processor, memory, temperature, received_per_second, sent_per_second)
SELECT id, @minute, sqlc.narg(processor), sqlc.narg(memory), sqlc.narg(temperature), sqlc.narg(received_per_second), sqlc.narg(sent_per_second)
FROM devices
WHERE id = @device_id
ON CONFLICT (device_id, minute) DO NOTHING;

-- name: ListSteps :many
SELECT
    max(minute)::timestamptz AS last_minute,
    coalesce(avg(processor), 'NaN')::double precision AS processor,
    coalesce(avg(memory), 'NaN')::double precision AS memory,
    coalesce(avg(temperature), 'NaN')::double precision AS temperature,
    coalesce(avg(received_per_second), 'NaN')::double precision AS received_per_second,
    coalesce(avg(sent_per_second), 'NaN')::double precision AS sent_per_second
FROM device_vitals
WHERE device_id = @device_id AND minute > @after AND minute <= @until
GROUP BY date_bin(make_interval(secs => @step_seconds::double precision), minute - interval '1 minute', 'epoch'::timestamptz)
ORDER BY last_minute;

-- name: DeleteOldMinutes :exec
DELETE FROM device_vitals AS old
WHERE old.minute < @kept_from
   OR old.minute <= (SELECT kept.minute FROM device_vitals AS kept ORDER BY kept.minute DESC OFFSET @at_most LIMIT 1);

-- name: CountMinutes :one
SELECT count(*) AS minutes, coalesce(min(minute), @until)::timestamptz AS since
FROM device_vitals
WHERE device_id = @device_id AND minute > @after AND minute <= @until;
