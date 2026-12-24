import { commandsLike, fileSuggestion } from './suggestion';
import { complete, tokenAt } from './token';

const at = (marked: string) => tokenAt(marked.replace('|', ''), marked.indexOf('|'));

test('a slash asks for a command only as the first word', () => {
  expect(at('/|')).toEqual({ kind: 'command', query: '', start: 0, end: 1 });
  expect(at('  /com|pact now')).toEqual({ kind: 'command', query: 'compact', start: 2, end: 10 });
  expect(at('look at /us|r')).toBeUndefined();
  expect(at('/compact |')).toBeUndefined();
  expect(at('|/compact')).toBeUndefined();
});

test('an at sign asks for a file wherever a word begins', () => {
  expect(at('see @comp|')).toEqual({ kind: 'file', query: 'comp', start: 4, end: 9 });
  expect(at('see (@|')).toEqual({ kind: 'file', query: '', start: 5, end: 6 });
  expect(at('@"my fi|')).toBeUndefined();
  expect(at('@"my|')).toEqual({ kind: 'file', query: 'my', start: 0, end: 4 });
  expect(at('me@example|')).toBeUndefined();
  expect(at('see |@comp')).toBeUndefined();
  expect(at('a\n@b| c')).toEqual({ kind: 'file', query: 'b', start: 2, end: 4 });
});

test('a caret beyond the text counts as its end', () => {
  expect(tokenAt('@a', 9)).toEqual({ kind: 'file', query: 'a', start: 0, end: 2 });
  expect(tokenAt('', 9)).toBeUndefined();
});

test('the choice takes the place of the word and leaves the caret behind it', () => {
  const token = { kind: 'file', query: 'b', start: 4, end: 6 } as const;
  expect(complete('see @b', token, '@src/b.ts')).toEqual({ text: 'see @src/b.ts ', caret: 14 });
  expect(complete('see @b now', token, '@b.ts')).toEqual({ text: 'see @b.ts now', caret: 10 });
  expect(complete('see @b\nnow', token, '@b.ts')).toEqual({ text: 'see @b.ts\nnow', caret: 9 });
});

test('commands that begin with the word come before those that only hold it', () => {
  const names = ['tidy-review', 'preview', 'review', 'other', 'plugin:review'];
  const commands = names.map((name) => ({ name, insert: `/${name}` }));
  expect(commandsLike(commands, 'Rev').map(({ insert }) => insert)).toEqual([
    '/review',
    '/tidy-review',
    '/plugin:review',
    '/preview',
  ]);
  expect(commandsLike(commands, '')).toHaveLength(5);
  expect(commandsLike([{ name: 'a', insert: '$a', hint: '[file]', about: 'Do it' }], 'a')).toEqual([
    { name: '$a [file]', about: 'Do it', insert: '$a' },
  ]);
});

test('a file is named first and its folder after it', () => {
  expect(fileSuggestion({ path: 'src/app/a.ts', insert: '@src/app/a.ts' })).toEqual({
    name: 'a.ts',
    about: 'src/app',
    insert: '@src/app/a.ts',
  });
  expect(fileSuggestion({ path: 'a.ts', insert: '@a.ts' }).about).toBe('');
});
