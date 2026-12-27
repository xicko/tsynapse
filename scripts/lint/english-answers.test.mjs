import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';

import { ESLint, Linter } from 'eslint';

const root = fileURLToPath(new URL('../..', import.meta.url));
const eslint = new ESLint({ cwd: root });

const places = [
  'apps/mobile/src/features/later/later-sheet.tsx',
  'apps/mobile/src/navigation/sidebar.tsx',
  'packages/api/src/client.ts',
];

const refused = {
  'the beginning of an answer': "problem?.detail?.startsWith('no route for ');",
  'a part of a message': "errors.some(({ message }) => message?.includes('unexpected property'));",
  'a whole reason': "const isAway = session.reason === 'the computer is away';",
  'a form of a failure': '/usage limit/.test(failure);',
};

const allowed = {
  'a type': "problem?.type === 'urn:tsynapse:unknown-route';",
  'a kind in one word': "detail === 'crew';",
  'what somebody looks for': 'message.includes(wanted);',
};

async function faultsIn(place, code) {
  const { languageOptions, rules } = await eslint.calculateConfigForFile(place);
  const config = {
    files: ['**/*.tsx'],
    languageOptions: { parser: languageOptions.parser },
    rules: { 'no-restricted-syntax': rules['no-restricted-syntax'] },
  };
  return new Linter().verify(code, [config], { filename: 'part.tsx' });
}

for (const [name, code] of Object.entries(refused)) {
  test(`nobody asks for ${name} in English`, async () => {
    for (const place of places) assert.equal((await faultsIn(place, code)).length, 1, place);
  });
}

for (const [name, code] of Object.entries(allowed)) {
  test(`the app may ask for ${name}`, async () => {
    for (const place of places) assert.deepEqual(await faultsIn(place, code), [], place);
  });
}

test('only the words of an older hub are known', async () => {
  const [known] = Object.values(refused);
  assert.deepEqual(await faultsIn('apps/mobile/src/hub/older-hub.ts', known), []);
});
