import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { trackedFiles } from './files.mjs';
import { tellMap, tellTheRest } from './map.mjs';
import { findParts } from './map/parts.mjs';
import { readSections } from './map/promises.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const files = trackedFiles();
const parts = findParts(files, root);

test('each part of the API has a folder of the hub', () => {
  const lost = parts.filter(({ hub }) => hub.length === 0).map(({ name }) => name);
  assert.equal(
    lost.length,
    0,
    `The routes of ${lost.join(', ')} have no folder. The map finds it by core.Operation("<name>" in a file of server/internal.`,
  );
});

test('a part knows its folders, its messages, its page and its document', () => {
  const clipboard = parts.find(({ name }) => name === 'clipboard');
  assert.deepEqual(clipboard.hub, ['server/internal/clipboard']);
  assert.deepEqual(clipboard.node, ['server/internal/node/clipboard']);
  assert.deepEqual(clipboard.app, ['apps/mobile/src/features/clipboard']);
  assert.deepEqual(clipboard.pages, ['/copied  apps/mobile/src/app/(hub)/(tabs)/copied.tsx']);
  assert.deepEqual(clipboard.read, ['docs/architecture/clipboard.md']);
  const adb = parts.find(({ name }) => name === 'adb');
  assert.equal(adb.keep[0], 'docs/security.md#phones-over-adb');
  assert.ok(adb.link.includes('adb.connect') && adb.node.includes('server/internal/node/adb'));
});

test('a part names the decisions that its documents link to', () => {
  const whyOf = (wanted) => parts.find(({ name }) => name === wanted).why;
  assert.deepEqual(whyOf('explorer'), ['docs/decisions/files.md  #the-file-explorer']);
  assert.deepEqual(whyOf('jobs'), ['docs/decisions/schedules.md']);
  assert.match(whyOf('adb').join(), /^docs\/decisions\/phones\.md {2}#adb .*#root /);
});

test('every file of decisions is named by a part or at the end', () => {
  const pages = files.filter((file) => /^docs\/decisions\/[\w-]+\.md$/.test(file));
  const named = new Set(parts.flatMap(({ why }) => why.map((line) => line.split('  ')[0])));
  const end = tellTheRest(files, root)
    .split('\n')
    .map((line) => line.trim().split('  ')[0]);
  for (const page of pages) assert.notEqual(named.has(page), end.includes(page), page);
  assert.ok(end.includes('docs/decisions/foundations.md'));
});

test('a part without a page of its own names the page that shows it', () => {
  const folders = parts.find(({ name }) => name === 'folders');
  assert.ok(folders.pages.some((page) => page.startsWith('/storage ')));
});

test('a word shows only what has to do with it', () => {
  const told = tellMap(files, root, 'Wake');
  assert.match(told, /^devices$/m);
  assert.match(told, /^ {2}routes POST \/devices\/\{deviceId\}\/wake$/m);
  assert.match(told, /^ {2}node {3}server\/internal\/node\/wake$/m);
  assert.doesNotMatch(told, /adb-port|node\/battery/);
  assert.equal(tellMap(files, root, 'heavy'), 'other folders\n  server/internal/node/heavy');
  assert.equal(tellMap(files, root, 'nothing is named so'), '');
});

test('without a word each part has one line', () => {
  const lines = tellMap(files, root).split('\n\n')[0].split('\n');
  assert.equal(lines.length, parts.length + 1);
});

test('every section with promises is named by a part or at the end', () => {
  const sections = readSections((file) => readFileSync(join(root, file), 'utf8'));
  const named = new Set(parts.flatMap(({ keep }) => keep));
  const end = tellTheRest(files, root);
  for (const { place } of sections) {
    const [page, anchor] = place.split('#');
    const isAtTheEnd = end
      .split('\n')
      .some((line) => line.includes(`  ${page}  `) && line.split(' ').includes(`#${anchor}`));
    assert.notEqual(named.has(place), isAtTheEnd, place);
  }
  assert.match(end, /#browsers .*#what-goes-into-a-release/);
  assert.ok(parts.find(({ name }) => name === 'backups').keep.length > 0);
});
