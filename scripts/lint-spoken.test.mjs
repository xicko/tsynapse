import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';

import { ESLint, Linter } from 'eslint';

const root = fileURLToPath(new URL('..', import.meta.url));
const eslint = new ESLint({ cwd: root });

const places = [
  'apps/mobile/src/components/notice.tsx',
  'apps/mobile/src/features/later/later-sheet.tsx',
  'apps/mobile/src/navigation/sidebar.tsx',
  'packages/ui/src/components/states.tsx',
];

const silent = {
  'a view with a message': '<View role="alert"><Text>Not saved</Text></View>;',
  'a column that says how it went': '<YStack gap="$2" role="status"><Text>Saved</Text></YStack>;',
  'a row that changes': '<XStack aria-live="polite"><Text>3 wait</Text></XStack>;',
};

const heard = {
  'a card': '<Spoken role="alert"><Text>Not saved</Text></Spoken>;',
  'a text': '<Text role="status">Saved</Text>;',
  'a place that loads and says only its name': '<View role="status" aria-label="Loading" />;',
  'a part that is told later': "<View aria-live={waits ? 'off' : 'polite'} />;",
};

async function faultsIn(place, code) {
  const { languageOptions, rules } = await eslint.calculateConfigForFile(place);
  const parser = { parser: languageOptions.parser, parserOptions: { ecmaFeatures: { jsx: true } } };
  const config = {
    files: ['**/*.tsx'],
    languageOptions: parser,
    rules: { 'no-restricted-syntax': rules['no-restricted-syntax'] },
  };
  return new Linter().verify(code, [config], { filename: 'part.tsx' });
}

for (const [name, code] of Object.entries(silent)) {
  test(`${name} would be silent on a phone, and is refused`, async () => {
    for (const place of places) assert.equal((await faultsIn(place, code)).length, 1, place);
  });
}

for (const [name, code] of Object.entries(heard)) {
  test(`${name} may stay`, async () => {
    for (const place of places) assert.deepEqual(await faultsIn(place, code), [], place);
  });
}
