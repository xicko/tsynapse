import { allowCommand, forgetCommand } from './allow-command';

test('a path with a quote stays one word of the command', () => {
  expect(allowCommand("/Users/o'neil/tsyn", 'a2V5', 'everything')).toBe(
    `sudo '/Users/o'\\''neil/tsyn' owner-key --allow a2V5`,
  );
});

test('a command for dangerous steps names only them', () => {
  expect(allowCommand('/bin/tsyn', 'a2V5', 'steps')).toBe(
    `sudo '/bin/tsyn' owner-key --allow a2V5 --for steps`,
  );
  expect(forgetCommand('/bin/tsyn', 'steps')).toBe(
    `sudo '/bin/tsyn' owner-key --forget --for steps`,
  );
});
