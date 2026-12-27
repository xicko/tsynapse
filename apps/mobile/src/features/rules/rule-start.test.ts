import { fewWordsOf } from './rule-start';

type Files = { readonly readFileSync: (file: string, encoding: 'utf8') => string };
type Example = { readonly title: string; readonly words: string };

const { readFileSync } = jest.requireActual<Files>('node:fs');
const root = (expect.getState().testPath ?? '').replace(/apps.mobile.+$/, '');
const examples = JSON.parse(
  readFileSync(`${root}server/internal/rules/testdata/words-of-titles.json`, 'utf8'),
) as readonly Example[];

test.each(examples)('of “$title” a rule takes “$words”', ({ title, words }) => {
  expect(fewWordsOf(title)).toBe(words);
});
