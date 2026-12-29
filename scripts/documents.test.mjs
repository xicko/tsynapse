import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import { posix } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { trackedFiles } from './files.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const files = trackedFiles();
const read = (file) => readFileSync(`${root}${file}`, 'utf8');

const fileInText = /`(\w[\w@./-]*\.(?:go|json|kt|md|mjs|rs|sh|sql|toml|tsx?|ya?ml))`/g;
const hookInText = /`(use[A-Z]\w+)`/g;
const testInText = /`(Test[A-Z]\w+)`/g;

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

test('a document names only tests of Go that are there', () => {
  const names = named(testInText);
  assert.ok(names.length > 200);
  const code = files.filter((file) => /^server\/.*_test\.go$/.test(file)).map(read);
  const known = new Set(
    code.flatMap((text) => Array.from(text.matchAll(/^func (Test\w+)\(/gm), ([, name]) => name)),
  );
  assert.deepEqual(
    lostOf(names, (name) => known.has(name)),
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

const blocks = documents
  .filter(({ file }) => file !== 'AGENTS.md')
  .flatMap(({ file, text }) =>
    Array.from(text.matchAll(/^ *```(?:bash|sh)\n([\s\S]*?)^ *```/gm), ([, block]) => ({
      file,
      block,
    })),
  );

test('a command can be copied: no <name> that a shell takes for a redirection', () => {
  assert.ok(blocks.length > 20);
  const withPlaceholder = blocks.flatMap(({ file, block }) =>
    Array.from(block.matchAll(/<[a-z][^<>\n]*>/g), ([found]) => `${file}: ${found}`),
  );
  assert.deepEqual(withPlaceholder, []);
});

test('a document names only commands of pnpm that work from the root', () => {
  const scriptsOf = (file) => new Set(Object.keys(JSON.parse(read(file)).scripts ?? {}));
  const packages = new Map(
    files
      .filter((file) => /^(apps|packages)\/[^/]+\/package\.json$/.test(file))
      .map((file) => [JSON.parse(read(file)).name, scriptsOf(file)]),
  );
  const ofPnpm = new Set([
    'add',
    'dlx',
    'exec',
    'install',
    'licenses',
    'outdated',
    'patch',
    'run',
    'up',
  ]);
  const ofRoot = scriptsOf('package.json');
  const guides = documents.filter(
    ({ file }) => !/^docs\/decisions\/|security-of-agents/.test(file),
  );
  const commands = guides.flatMap(({ file, text }) =>
    Array.from(
      text.matchAll(/(?<=^|`|\n *|&& )pnpm (?:--filter (\S+) )?([a-z][\w:-]*)/g),
      ([command, filter, name]) => ({ file, command, filter, name }),
    ),
  );
  assert.ok(commands.length > 60);
  const lost = commands.filter(
    ({ filter, name }) => !ofPnpm.has(name) && !(filter ? packages.get(filter) : ofRoot)?.has(name),
  );
  assert.deepEqual(
    lost.map(({ file, command }) => `${file}: ${command}`),
    [],
  );
});

const withoutBlocks = (text) => text.replaceAll(/^ *```[\s\S]*?^ *```/gm, '');

const anchorOf = (heading) =>
  heading
    .replaceAll(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .toLowerCase()
    .replaceAll(/[^\p{L}\p{N}\-_ ]/gu, '')
    .replaceAll(' ', '-');

test('a link in a document leads to a file and a heading that are there', () => {
  const anchors = new Map(
    documents.map(({ file, text }) => [
      file,
      new Set(Array.from(withoutBlocks(text).matchAll(/^#+ (.+)$/gm), ([, one]) => anchorOf(one))),
    ]),
  );
  const links = documents.flatMap(({ file, text }) =>
    Array.from(withoutBlocks(text).matchAll(/\]\((?!\w+:)([^)\s]+)\)/g), ([, link]) => {
      const [path, anchor] = link.split('#');
      const target = path ? posix.join(posix.dirname(file), path) : file;
      return { file, link, target, anchor };
    }),
  );
  assert.ok(links.length > 150);
  const lost = links.filter(
    ({ target, anchor }) =>
      !existsSync(`${root}${target}`) || (anchor && !(anchors.get(target)?.has(anchor) ?? true)),
  );
  assert.deepEqual(
    lost.map(({ file, link }) => `${file}: ${link}`),
    [],
  );
});

test('the badges say what the project is made with', () => {
  const found = read('README.md').matchAll(/badge\/([A-Za-z]+)-([\w.]+)-/g);
  const badges = Object.fromEntries(Array.from(found, ([, name, value]) => [name, value]));
  const versionIn = (file, form) => form.exec(read(file))?.[1];
  assert.deepEqual(badges, {
    license: versionIn('LICENSE', /^(MIT) License/),
    Go: versionIn('server/go.mod', /^go (\d+\.\d+)/m),
    Expo: versionIn('apps/mobile/package.json', /"expo": "~(\d+)\./),
    Tauri: versionIn('apps/desktop/src-tauri/Cargo.toml', /^tauri = \{ version = "(\d+)\./m),
    PostgreSQL: versionIn('deploy/compose.yml', /postgres:(\d+)-/),
  });
});
