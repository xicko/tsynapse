import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { trackedFiles } from './files.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const files = trackedFiles();
const read = (file) => readFileSync(`${root}${file}`, 'utf8');

const settings = 'apps/mobile/src/features/settings';
const rows = [
  `${settings}/settings-screen.tsx`,
  `${settings}/this-device/this-device.ts`,
  'apps/mobile/src/features/hub-status/hub-row.tsx',
].flatMap((file) =>
  Array.from(read(file).matchAll(/\btitle(?:=\{|: )t`([^`]+)`/g), ([, title]) =>
    title.toLowerCase(),
  ),
);

const texts = files
  .filter((file) => /^apps\/mobile\/src\/.*(?<!\.test)\.tsx?$/.test(file))
  .map(read)
  .join('\n')
  .toLowerCase();

const ways = files
  .filter((file) => file.endsWith('.md'))
  .flatMap((file) =>
    Array.from(read(file).matchAll(/\*\*(settings > [^*]+)\*\*/gi), ([, way]) => ({
      file,
      way,
      steps: way.toLowerCase().split(' > ').slice(1),
    })),
  );

const wrong = (isWrong) => ways.filter(isWrong).map(({ file, way }) => `${file}: ${way}`);

test('a way in a document begins with a row of the settings', () => {
  assert.ok(rows.length >= 8);
  assert.ok(ways.length > 20);
  assert.deepEqual(
    wrong(({ steps }) => !rows.includes(steps[0])),
    [],
  );
});

test('a way in a document goes on with names that the app shows', () => {
  const isShown = (name) => texts.includes(`t\`${name}\``) || texts.includes(`t\`${name}…\``);
  assert.deepEqual(
    wrong(({ steps }) => !steps.every(isShown)),
    [],
  );
});
