import { lineName, numberedLines } from './numbered-lines';

const places = (diff: string) =>
  numberedLines(diff).map(({ place }) => (place ? `${place.side} ${place.line}` : ''));

test('every line knows its number in the file', () => {
  const diff = '@@ -4,3 +4,4 @@ func\n same\n-old\n+new\n+newer\n last\n@@ -20 +21 @@\n-a\n+b';
  expect(places(diff)).toEqual([
    '',
    'new 4',
    'old 5',
    'new 5',
    'new 6',
    'new 7',
    '',
    'old 20',
    'new 21',
  ]);
  expect(numberedLines(diff)[2]).toMatchObject({ content: 'old', text: '− old', lines: 1 });
});

test('a new and a deleted file count from one', () => {
  expect(places('@@ -0,0 +1,2 @@\n+a\n+b')).toEqual(['', 'new 1', 'new 2']);
  expect(places('@@ -1 +0,0 @@\n-a\n\\ No newline at end of file')).toEqual(['', 'old 1', '']);
});

test('a hunk without a place has no numbers', () => {
  expect(places('@@ @@\n-a\n+b')).toEqual(['', '', '']);
});

test('a removed line says so', () => {
  expect(lineName({ side: 'old', line: 3 })).toBe('line 3, removed');
  expect(lineName({ side: 'new', line: 3 })).toBe('line 3');
});
