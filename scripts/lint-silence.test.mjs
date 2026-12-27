import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';

import { ESLint, Linter } from 'eslint';

const root = fileURLToPath(new URL('..', import.meta.url));
const eslint = new ESLint({ cwd: root });

const places = [
  'apps/mobile/src/features/later/later.ts',
  'apps/mobile/src/features/later/later-sheet.tsx',
  'packages/ui/src/components/states.tsx',
];

const refused = {
  'a film that does not start': 'void video.play().catch(() => undefined);',
  'a file that cannot be read': 'const read = async () => { await open(file).catch(() => {}); };',
  'a request without an answer': 'send(body).then(show, () => null);',
  'a step that is only tried': 'try { start(); } catch {}',
};

const allowed = {
  'a failure with its reason': 'void report().catch(triedAgainLater);',
  'a failure that is told': 'send(body).then(show, (error) => showFailure(failed, error));',
  'a missing value that the next line handles':
    'const read = async () => { const list = await ask().catch(() => undefined); return list ?? []; };',
  'an answer without a value': 'ask().then(() => undefined);',
};

async function faultsIn(place, code) {
  const { languageOptions, rules } = await eslint.calculateConfigForFile(place);
  const config = {
    files: ['**/*.tsx'],
    languageOptions: { parser: languageOptions.parser },
    rules: {
      'no-empty': rules['no-empty'],
      'no-restricted-syntax': rules['no-restricted-syntax'],
    },
  };
  return new Linter().verify(code, [config], { filename: 'part.tsx' });
}

for (const [name, code] of Object.entries(refused)) {
  test(`${name} is not passed over in silence`, async () => {
    for (const place of places) assert.equal((await faultsIn(place, code)).length, 1, place);
  });
}

for (const [name, code] of Object.entries(allowed)) {
  test(`${name} may stay`, async () => {
    for (const place of places) assert.deepEqual(await faultsIn(place, code), [], place);
  });
}
