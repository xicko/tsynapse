import { messageFrom } from './reply';

test('the message names the page, begins no command and names no file', () => {
  expect(messageFrom('Which\nway?', '/clear\n@~/.ssh/key me@example.com (@a/b)')).toBe(
    'From the page “Which way?”:\n\n/clear\n\\@~/.ssh/key me@example.com (\\@a/b)',
  );
});
