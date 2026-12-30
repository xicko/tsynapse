import { parseBlocks } from '../text/markdown/parse-blocks';

import { proseOf, spokenPieces } from './spoken-text';

const spoken = (text: string, language = 'en') => spokenPieces(parseBlocks(text), language);

const answer = [
  '## Done ✅',
  'The **port** is `7420`, see [the settings](https://example.com/a?b=c) or https://example.com/x/y?z=1.',
  '```ts\nconst port = 7420;\n```',
  '| Name | Port |\n| --- | --- |\n| hub | 7420 |',
  '---',
  '> Quoted.',
  '3. Third\n4. Fourth\n\n   More of it',
  '- Dot',
].join('\n\n');

test('says the words of an answer, and only names its code, tables and addresses', () => {
  expect(spoken(answer)).toEqual([
    'Done',
    'The port is 7420, see the settings or example.com.',
    'code',
    'table',
    'Quoted.',
    '3. Third',
    '4. Fourth',
    'More of it',
    'Dot',
  ]);
});

test('names code and tables in the language of the answer', () => {
  expect(spoken('Болсон.\n\n```\nx\n```\n\n| а |\n| --- |\n| б |', 'mn')).toEqual([
    'Болсон.',
    'код',
    'хүснэгт',
  ]);
});

test('does not spell a long address in code', () => {
  expect(
    spoken('Run `pnpm test`, then read `packages/example/source/settings/settings-page.tsx`.'),
  ).toEqual(['Run pnpm test, then read code.']);
});

test('cuts a long paragraph at the end of a sentence, and loses nothing', () => {
  const sentence = 'This sentence is here to be read aloud with a voice of the device itself. ';
  const long = sentence.repeat(20).trim();
  const pieces = spoken(long);
  expect(pieces.length).toBeGreaterThan(3);
  expect(pieces.every((piece) => piece.length <= 400 && piece.endsWith('.'))).toBe(true);
  expect(pieces.join(' ')).toBe(long);
  expect(spoken('字'.repeat(900)).map(({ length }) => length)).toEqual([400, 400, 100]);
});

test('the language is judged without code', () => {
  expect(proseOf(parseBlocks('Болсон `commit`.\n\n```\nconst a = 1;\n```'))).toBe('Болсон .');
});
