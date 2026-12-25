import { rollBetween, textOf, wordsOf, type RollingPart, type Token } from './rolling-parts';

const inWords = { by: 'words', joins: true } as const;
const plain = (text: string): readonly RollingPart[] => [{ text }];
const shown = (tokens: readonly Token[]) =>
  tokens.map(({ text, stays }) => (stays === undefined ? `[${text}]` : text)).join('');
const between = (from: string, to: string) => {
  const { before, after } = rollBetween(plain(from), plain(to), inWords);
  return [shown(before), shown(after)];
};

test('only the words that change roll, and what stays keeps together', () => {
  expect(between('Running make two', 'Ran make two')).toEqual([
    '[Running] make two',
    '[Ran] make two',
  ]);
  expect(between('Ran 1 command', 'Ran 2 commands')).toEqual([
    'Ran [1] [command]',
    'Ran [2] [commands]',
  ]);
});

test('a digit stays only at its own place in the number', () => {
  expect(between('Ran 12 commands', 'Ran 13 commands')).toEqual([
    'Ran 1[2] commands',
    'Ran 1[3] commands',
  ]);
  expect(between('0:09', '0:10')).toEqual(['0:[09]', '0:[10]']);
  expect(between('99', '100')).toEqual(['[99]', '[100]']);
});

test('what stays is found in the same order on both lines', () => {
  const { before, after } = rollBetween(
    plain('Read 2 files'),
    plain('Read 2 files, ran 3 commands'),
    inWords,
  );
  const stayed = (tokens: readonly Token[]) =>
    tokens.filter(({ stays }) => stays !== undefined).map(({ stays, text }) => [stays, text]);
  expect(stayed(before)).toEqual(stayed(after));
});

test('a number that gets smaller rolls the other way', () => {
  const falls = (from: string, to: string) => rollBetween(plain(from), plain(to), inWords).falls;
  expect(falls('3 helpers work', '2 helpers work')).toBe(true);
  expect(falls('2 helpers work', '3 helpers work')).toBe(false);
  expect(falls('Working', 'Thinking')).toBe(false);
});

test('phrases roll as a whole', () => {
  const { before, after } = rollBetween(
    plain('Read the tests · 1:05'),
    plain('Read the code · 1:05'),
    { by: 'phrases', joins: true },
  );
  expect([shown(before), shown(after)]).toEqual([
    '[Read the tests] · 1:05',
    '[Read the code] · 1:05',
  ]);
});

test('the same word with another look is another word', () => {
  const { before, after } = rollBetween(
    [{ text: 'Read ' }, { text: 'notes.md', look: 'code' }],
    [{ text: 'Read ' }, { text: 'notes.md' }],
    inWords,
  );
  expect([shown(before), shown(after)]).toEqual(['Read [notes.md]', 'Read [notes.md]']);
  expect(before.map(({ look }) => look)).toEqual([undefined, 'code']);
});

test('no text is lost on either line', () => {
  const [from, to] = ['Changed 3 files, +12 −4', 'Changed 11 files and read 2'];
  const { before, after } = rollBetween(plain(from), plain(to), inWords);
  expect(textOf(before)).toBe(from);
  expect(textOf(after)).toBe(to);
  for (const tokens of [before, after]) {
    expect(new Set(tokens.map(({ key }) => key)).size).toBe(tokens.length);
  }
});

test('on more lines each word is on its own, with its digits', () => {
  const { after } = rollBetween(plain('Ran 12 commands'), plain('Ran 13 commands, read 1 file'), {
    by: 'words',
    joins: false,
  });
  const words = wordsOf(after).map((word) => word.map(({ text }) => text));
  expect(words).toEqual([['Ran'], ['1', '3'], ['commands,'], ['read'], ['1'], ['file']]);
});
