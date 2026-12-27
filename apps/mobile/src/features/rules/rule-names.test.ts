import type { Rule } from '@tsynapse/api';

import type { Language } from '@/language/language';

import type * as Words from './rule-words';

type Files = { readonly readFileSync: (file: string, encoding: 'utf8') => string };
type Told = Readonly<Record<Language, string>>;
type Example = {
  readonly trigger: Rule['trigger'];
  readonly triggerName?: Told;
  readonly actions: readonly {
    readonly kind: Rule['actions'][number]['kind'];
    readonly targetName: Told;
  }[];
  readonly name: Told;
};

const { readFileSync } = jest.requireActual<Files>('node:fs');
const root = (expect.getState().testPath ?? '').replace(/apps.mobile.+$/, '');
const examples = JSON.parse(
  readFileSync(`${root}server/internal/rules/testdata/names.json`, 'utf8'),
) as readonly Example[];

const wordsIn = {} as Record<Language, typeof Words>;

beforeAll(async () => {
  wordsIn.en = await import('./rule-words');
  await jest.isolateModulesAsync(async () => {
    const [{ speak }, { messages }] = await Promise.all([
      import('@/language/speak'),
      import('@/language/mn.po'),
    ]);
    speak('mn', messages);
    wordsIn.mn = await import('./rule-words');
  });
});

describe.each(['en', 'mn'] as const)('in %s', (language) => {
  test.each(examples)('a rule is named “$name.en”', ({ trigger, triggerName, actions, name }) => {
    const { asName, sentenceOf } = wordsIn[language];
    const sentence = sentenceOf({
      trigger,
      triggerName: triggerName?.[language],
      actions: actions.map(({ kind, targetName }) => ({ kind, targetName: targetName[language] })),
    });
    expect(asName(sentence)).toBe(name[language]);
  });
});
