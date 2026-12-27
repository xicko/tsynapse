import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';

import { ESLint, Linter } from 'eslint';

const root = fileURLToPath(new URL('..', import.meta.url));
const eslint = new ESLint({ cwd: root });

const places = [
  'apps/mobile/src/features/later/later.test.ts',
  'apps/mobile/src/features/later/later.test.tsx',
  'apps/mobile/src/testing/fake-hub.ts',
  'packages/ui/src/components/later.test.web.tsx',
];

async function faultsIn(place, code) {
  const { languageOptions, rules } = await eslint.calculateConfigForFile(place);
  const config = {
    files: ['**/*.tsx'],
    languageOptions: { parser: languageOptions.parser },
    rules: { 'no-restricted-syntax': rules['no-restricted-syntax'] },
  };
  return new Linter().verify(code, [config], { filename: 'part.tsx' });
}

const refused = {
  'a number': 'const rest = () => act(() => new Promise((done) => setTimeout(done, 50)));',
  'a name': 'const rest = (time) => new Promise((done) => setTimeout(done, time));',
};

const allowed = {
  'one turn': 'const turn = () => new Promise((done) => setTimeout(done, 0));',
  'an answer that comes later':
    'const later = () => new Promise((done) => { setTimeout(() => { move(); done(); }, 1_500); });',
  'the thing itself': 'const shown = () => waitFor(() => expect(line()).toBeOnTheScreen());',
};

for (const [name, code] of Object.entries(refused)) {
  test(`a test does not wait for ${name}`, async () => {
    for (const place of places) assert.equal((await faultsIn(place, code)).length, 1, place);
  });
}

for (const [name, code] of Object.entries(allowed)) {
  test(`a test may wait for ${name}`, async () => {
    for (const place of places) assert.deepEqual(await faultsIn(place, code), [], place);
  });
}
