import assert from 'node:assert/strict';
import { globSync, readFileSync } from 'node:fs';
import { matchesGlob } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../../..', import.meta.url));
const read = (path) => readFileSync(`${root}/${path}`, 'utf8');
const find = (pattern) => globSync(pattern, { cwd: root });

const [, filter] = /paths: &paths\n(.*?)\n {2}push:/s.exec(read('.github/workflows/desktop.yml'));
const patterns = [...filter.matchAll(/- '(.+)'/g)].map(([, pattern]) => pattern);
const starts = (file) => patterns.some((pattern) => matchesGlob(file, pattern));

test('a change to the code of the node builds the desktop app', () => {
  const sources = [
    ...find('server/cmd/tsyn/executors.go'),
    ...find('server/internal/node/**/*.go'),
  ].filter((file) => !file.endsWith('_test.go'));
  const imported = sources.flatMap((file) =>
    [...read(file).matchAll(/"github\.com\/xicko\/tsynapse\/(server\/internal\/.+)"/g)].map(
      ([, folder]) => folder,
    ),
  );
  const folders = [...new Set(imported)];
  assert.ok(folders.includes('server/internal/config'));
  const missing = folders.filter((folder) => !starts(`${folder}/any.go`));
  assert.equal(
    missing.length,
    0,
    `The node uses ${missing.join(', ')}. Add each with /** to the paths in .github/workflows/desktop.yml.`,
  );
});

test('a change to a file that the Rust code reads builds the desktop app', () => {
  const embedded = find('apps/desktop/src-tauri/src/**/*.rs').flatMap((file) =>
    [...read(file).matchAll(/include_str!\("([^"]+)"\)/g)].map(([, path]) =>
      new URL(path, `file:///${file}`).pathname.slice(1),
    ),
  );
  assert.ok(embedded.length > 0);
  assert.deepEqual(
    embedded.filter((file) => !starts(file)),
    [],
  );
});

test('a new version of a shared package builds the desktop app', () => {
  const files = [
    'pnpm-lock.yaml',
    'server/go.mod',
    'server/monterey/go.mod',
    'server/monterey/go.sum',
    'server/cmd/macos-minimum/main.go',
    'apps/mobile/package.json',
  ];
  assert.deepEqual(
    files.filter((file) => !starts(file)),
    [],
  );
});
