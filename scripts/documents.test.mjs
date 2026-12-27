import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { trackedFiles } from './files.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const files = trackedFiles();
const read = (file) => readFileSync(`${root}${file}`, 'utf8');

const fileInText = /`(\w[\w@./-]*\.(?:go|json|kt|md|mjs|rs|sh|sql|toml|tsx?|ya?ml))`/g;
const hookInText = /`(use[A-Z]\w+)`/g;

const notOurs = {
  'SKILL.md': 'an agent brings it',
  'apps/mobile/google-services.json': 'the owner puts it there',
  'google-services.json': 'the owner gets it from Firebase',
  'libs.versions.toml': 'a file of React Native',
  'org.json': 'a part of Android',
  'release-keys.json': 'made on the computer that builds',
  'removed-worktrees.json': 'the node writes it',
  'sdk.d.ts': 'a file of the Claude Agent SDK',
  'settings.json': 'the desktop app writes it',
  useCheckbox: 'React Aria has it',
  useComboBoxState: 'React Aria has it',
};

const documents = files
  .filter((file) => file.endsWith('.md'))
  .map((file) => ({ file, text: read(file) }));

const named = (pattern) =>
  documents.flatMap(({ file, text }) =>
    Array.from(text.matchAll(pattern), ([, name]) => ({ file, name })),
  );

const lostOf = (names, isThere) =>
  names
    .filter(({ name }) => !notOurs[name] && !isThere(name))
    .map(({ file, name }) => `${file} names ${name}`);

test('a document names only files that are there', () => {
  const names = named(fileInText);
  assert.ok(names.length > 100);
  const isThere = (name) => files.some((file) => `/${file}`.endsWith(`/${name}`));
  assert.deepEqual(lostOf(names, isThere), []);
});

test('a document names only hooks that are there', () => {
  const code = files.filter((file) => /^(apps|packages)\/.*\.tsx?$/.test(file)).map(read);
  const known = new Set(code.flatMap((text) => text.match(/\buse[A-Z]\w+/g) ?? []));
  assert.deepEqual(
    lostOf(named(hookInText), (name) => known.has(name)),
    [],
  );
});

test('what is not ours is still named', () => {
  const names = new Set([...named(fileInText), ...named(hookInText)].map(({ name }) => name));
  assert.deepEqual(
    Object.keys(notOurs).filter((name) => !names.has(name)),
    [],
  );
});

test('every event of the hub is in the catalogue', () => {
  const inCode = read('server/internal/events/types.go').matchAll(/ Type = "([^"]+)"$/gm);
  const inCatalogue = read('docs/realtime.md').matchAll(/^\| `([^`]+)`/gm);
  const events = Array.from(inCode, ([, event]) => event).toSorted();
  assert.ok(events.length > 30);
  assert.deepEqual(Array.from(inCatalogue, ([, event]) => event).toSorted(), events);
});
