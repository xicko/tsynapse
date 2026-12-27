import type { Language } from '@/language/language';

import type * as Words from './tag-words';

type Files = { readonly readFileSync: (file: string, encoding: 'utf8') => string };
type Example = {
  readonly kind: Words.ActionKind;
  readonly targetName: string;
  readonly name: Readonly<Record<Language, string>>;
};

const { readFileSync } = jest.requireActual<Files>('node:fs');
const root = (expect.getState().testPath ?? '').replace(/apps.mobile.+$/, '');
const examples = JSON.parse(
  readFileSync(`${root}server/internal/tags/testdata/names.json`, 'utf8'),
) as readonly Example[];

const wordsIn = {} as Record<Language, typeof Words>;

beforeAll(async () => {
  wordsIn.en = await import('./tag-words');
  await jest.isolateModulesAsync(async () => {
    const [{ speak }, { messages }] = await Promise.all([
      import('@/language/speak'),
      import('@/language/mn.po'),
    ]);
    speak('mn', messages);
    wordsIn.mn = await import('./tag-words');
  });
});

describe.each(['en', 'mn'] as const)('in %s', (language) => {
  test.each(examples)('a tag is named “$name.en”', ({ kind, targetName, name }) => {
    const { nameForRules, usualName } = wordsIn[language];
    const usual = kind === 'start-rules' ? nameForRules : usualName(kind, targetName);
    expect(usual).toBe(name[language]);
  });
});
