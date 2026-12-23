import { linksOf, notePartsOf } from './note-parts';

const linkIn = (body: string) => notePartsOf(body).find(({ link }) => link)?.text;

test('a note without a link is one part', () => {
  expect(notePartsOf('Milk\nand eggs')).toEqual([{ text: 'Milk\nand eggs' }]);
});

test('text and links keep their order and every character', () => {
  const body = 'See https://example.com/a?b=1#c, then HTTP://example.org.\nBye';
  const parts = notePartsOf(body);
  expect(parts.map(({ text }) => text).join('')).toBe(body);
  expect(parts.flatMap(({ link }) => link ?? [])).toEqual([
    'https://example.com/a?b=1#c',
    'http://example.org/',
  ]);
});

test.each([
  ['(https://example.com/a)', 'https://example.com/a'],
  ['https://example.com/a_(b)', 'https://example.com/a_(b)'],
  ['(see https://example.com/a_(b)).', 'https://example.com/a_(b)'],
  ['[x](https://example.com/x)', 'https://example.com/x'],
  ['https://example.com/a...', 'https://example.com/a'],
  ['"https://example.com/a"', 'https://example.com/a'],
  ['http://hub:7420/files', 'http://hub:7420/files'],
])('in %s the link is %s', (body, link) => {
  expect(linkIn(body)).toBe(link);
});

test.each(['https://', 'ftp://example.com', 'example.com', 'javascript:alert(1)'])(
  '%s is only text',
  (body) => {
    expect(notePartsOf(body)).toEqual([{ text: body }]);
  },
);

test('a link that appears twice is offered once', () => {
  expect(linksOf('https://example.com and https://example.com')).toEqual(['https://example.com/']);
});
