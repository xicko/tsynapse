-- +goose Up
UPDATE rules SET name = replace(name, ' goes on, ', ' turns on, ')
WHERE trigger ->> 'kind' = 'device-on' AND name LIKE 'When % goes on, %' AND char_length(name) < 100;

UPDATE rules SET name = replace(name, ' goes off, ', ' turns off, ')
WHERE trigger ->> 'kind' = 'device-off' AND name LIKE 'When % goes off, %' AND char_length(name) < 100;

UPDATE rules SET name = replace(name, 'let all agents go on', 'let all agents continue')
WHERE name LIKE 'When %let all agents go on%' AND char_length(name) <= 97;

-- +goose Down
UPDATE rules SET name = replace(name, ' turns on, ', ' goes on, ')
WHERE trigger ->> 'kind' = 'device-on' AND name LIKE 'When % turns on, %';

UPDATE rules SET name = replace(name, ' turns off, ', ' goes off, ')
WHERE trigger ->> 'kind' = 'device-off' AND name LIKE 'When % turns off, %';

UPDATE rules SET name = replace(name, 'let all agents continue', 'let all agents go on')
WHERE name LIKE 'When %let all agents continue%';
