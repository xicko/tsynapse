import assert from 'node:assert/strict';
import { globSync, readFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { test } from 'node:test';

import { getCatalogs } from '@lingui/cli/api';
import { getConfig } from '@lingui/conf';

const root = join(import.meta.dirname, '../../..');
const config = getConfig({ configPath: join(root, 'lingui.config.js') });
const [catalog] = await getCatalogs(config);

const marked = globSync('{apps/mobile,packages/ui}/src/**/*.{ts,tsx}', { cwd: root })
  .filter((file) => !/\.test\.|\/testing\//.test(file))
  .map((file) => join(root, file))
  .filter((file) => readFileSync(file, 'utf8').includes('@lingui/core/macro'));

test('each file with a marked text is read for the translation', () => {
  const read = new Set(catalog.sourcePaths.map((file) => resolve(file)));
  assert.deepEqual(
    marked.filter((file) => !read.has(file)),
    [],
    'Lingui leaves out the folder of its catalog, src/language. Move the text beside it.',
  );
});

for (const locale of config.locales) {
  test(`each text of the app is in ${locale}.po`, async () => {
    const texts = await catalog.collect({ files: marked });
    const known = await catalog.read(locale);
    const missing = Object.entries(texts)
      .filter(([id]) => !known[id]?.translation)
      .map(([, { message, origin }]) => ({ message, file: origin[0][0] }));
    assert.deepEqual(
      missing,
      [],
      `Run pnpm texts, write the translation into apps/mobile/src/language/${locale}.po and mark it with "#, fuzzy" until a person has read it.`,
    );
  });
}
