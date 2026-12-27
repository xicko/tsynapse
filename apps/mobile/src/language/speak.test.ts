import { i18n } from '@lingui/core';
import { plural, t } from '@lingui/core/macro';

import { speak } from './speak';

const own = Intl.PluralRules;

function withoutRules(run: () => void) {
  Reflect.deleteProperty(Intl, 'PluralRules');
  try {
    jest.isolateModules(run);
  } finally {
    Object.assign(Intl, { PluralRules: own });
  }
}

const files = (count: number, name: string) =>
  plural(count, { 0: 'No files', one: `# file from ${name}`, other: `# files from ${name}` });

beforeEach(() => {
  speak('en');
});

test('a count chooses the whole sentence', () => {
  expect([0, 1, 2, 1_284].map((count) => files(count, 'laptop'))).toEqual([
    'No files',
    '1 file from laptop',
    '2 files from laptop',
    '1,284 files from laptop',
  ]);
});

test('a text that holds brackets of its own stays as it is', () => {
  const typed = '{name} # {count, plural}';
  expect(t`Not found: ${typed}`).toBe('Not found: {name} # {count, plural}');
});

test('a phone, which has no rules for a plural, gets them', () => {
  withoutRules(() => {
    jest.requireActual('intl-pluralrules');
    const rules = ['en', 'mn'].map((language) => new Intl.PluralRules(language));
    expect(Intl.PluralRules).not.toBe(own);
    expect(rules.map((rule) => [0, 1, 2, 21].map((count) => rule.select(count)))).toEqual([
      ['other', 'one', 'other', 'other'],
      ['other', 'one', 'other', 'other'],
    ]);
  });
});

test('the app speaks English', () => {
  expect(i18n.locale).toBe('en');
});
