import { movedRows, settledRows, type MovingRow } from './moving-rows';

const rowsOf = (keys: string): readonly MovingRow<string>[] =>
  Array.from(keys).map((key) => ({ key, row: key }));
const drawn = (rows: readonly MovingRow<string>[]) =>
  rows
    .map(({ row, moves }) => (moves === 'in' ? `+${row}` : moves === 'out' ? `-${row}` : row))
    .join(' ');
const change = (before: string, after: string) => drawn(movedRows(rowsOf(before), rowsOf(after)));

test.each([
  ['nothing changes', 'abc', 'abc', 'a b c'],
  ['a row leaves', 'abcd', 'acd', 'a -b c d'],
  ['the first one leaves', 'abc', 'bc', '-a b c'],
  ['the last one leaves', 'abc', 'ab', 'a b -c'],
  ['a row comes on top', 'abc', 'xabc', '+x a b c'],
  ['one comes while another leaves', 'abc', 'axc', 'a -b +x c'],
  ['a row goes to another place', 'abcd', 'bcad', '-a b c +a d'],
  ['a further page is only added', 'abc', 'abcde', 'a b c d e'],
])('%s', (_, before, after, expected) => {
  expect(change(before, after)).toBe(expected);
});

test('another list and a list that changes much are drawn at once', () => {
  expect(change('abc', 'xyz')).toBe('x y z');
  expect(change('abcdefghijklmnop', 'p')).toBe('p');
  expect(change('', 'abc')).toBe('a b c');
});

test('a row that has already closed itself is not closed again', () => {
  const rows = movedRows(rowsOf('abc'), rowsOf('ac'), (key) => key === 'b');
  expect(drawn(rows)).toBe('a c');
});

test('what leaves or comes goes on when the next change arrives', () => {
  const first = movedRows(rowsOf('abc'), rowsOf('xac'));
  expect(drawn(first)).toBe('+x a -b c');
  expect(drawn(movedRows(first, rowsOf('xac')))).toBe('+x a c');
});

test('what has come stays as it is and does not come again', () => {
  const came = settledRows(movedRows(rowsOf('abc'), rowsOf('xac')));
  expect(came.map(({ key, moves }) => [key, moves])).toEqual([
    ['x', 'here'],
    ['a', undefined],
    ['c', undefined],
  ]);
  expect(movedRows(came, rowsOf('xc')).map(({ moves }) => moves)).toEqual([
    'here',
    'out',
    undefined,
  ]);
});

test('no key is there twice while a row moves', () => {
  const keys = movedRows(rowsOf('abcd'), rowsOf('bcad')).map(({ key }) => key);
  expect(new Set(keys).size).toBe(keys.length);
});
