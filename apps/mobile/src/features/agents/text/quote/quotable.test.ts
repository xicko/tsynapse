import { asQuote, quotablePartsOf } from './quotable';

const answer = [
  '## What is **wrong**',
  '',
  'The port is `8080`, see [the page](https://example.com).',
  '',
  '1. Change the port',
  '2. Start it again',
  '',
  '```sh',
  'pnpm start',
  '',
  'pnpm test',
  '```',
  '',
  '---',
  '',
  '| a | b |',
  '|---|---|',
  '| 1 | 2 |',
].join('\n');

test('an answer is offered in the parts that a person sees', () => {
  const parts = quotablePartsOf(answer);
  expect(parts.map(({ shown }) => shown)).toEqual([
    'What is wrong',
    'The port is 8080, see the page.',
    'Change the port',
    'Start it again',
    'pnpm start\n\npnpm test',
    '| a | b |\n|---|---|\n| 1 | 2 |',
  ]);
  expect(new Set(parts.map(({ key }) => key)).size).toBe(parts.length);
  expect(parts[3]?.source).toBe('2. Start it again');
});

test('a quote keeps its lines and leaves room for the words below it', () => {
  expect(asQuote('pnpm start\n\npnpm test\n')).toBe('> pnpm start\n>\n> pnpm test\n\n');
});
