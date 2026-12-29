import { breakingAtHyphens, inTwoParts, isBlank, onOneLine } from './name-parts';

test.each([
  ['Q3 Board Deck — FINAL (revised) v12.pdf', 'Q3 Board Deck — FINAL (revised)', ' v12.pdf'],
  ['holiday.tar.gz', 'holiday', '.tar.gz'],
  ['IMG_20260914_183022_edited_final.HEIC', 'IMG_20260914_183022_edited_f', 'inal.HEIC'],
  ['a folder without an ending', 'a folder without an en', 'ding'],
  ['.env', '.e', 'nv'],
  ['J', 'J', ''],
  ['نور الهدى.pdf', 'نور الهدى.pdf', ''],
])('%s keeps what tells it apart', (name, start, end) => {
  expect(inTwoParts(name)).toEqual([start, end]);
  expect(start + end).toBe(name);
});

test('an emoji is never cut in two', () => {
  const [start, end] = inTwoParts('🦊🦊🦊🦊🦊🦊🦊🦊');
  expect([start, end]).toEqual(['🦊🦊🦊🦊', '🦊🦊🦊🦊']);
});

test.each([
  ['example-home-desktop', ['example-', 'home-', 'desktop']],
  ['a - b', ['a - b']],
  ['--force', ['--', 'force']],
  ['ends-', ['ends-']],
])('%s may break after a hyphen between letters', (name, parts) => {
  expect(breakingAtHyphens(name).split('\u200B')).toEqual(parts);
});

test('only spaces are no name', () => {
  expect(['', '  ', 'J'].map(isBlank)).toEqual([true, true, false]);
});

test('a line break inside of a name takes no second line', () => {
  expect(onOneLine('line\nbreak.txt')).toBe('line break.txt');
  expect(onOneLine('two\r\n\tparts')).toBe('two parts');
});
