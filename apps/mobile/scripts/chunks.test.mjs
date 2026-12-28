import assert from 'node:assert/strict';
import { test } from 'node:test';

import merging from '../bundler/merge-small-chunks.js';
import numbering from '../bundler/module-ids.js';

const moduleOf = (path, size) => ({
  path,
  output: [
    { type: 'js/module', data: { code: 'a'.repeat(size) } },
    { type: 'css', data: { code: 'b'.repeat(1_000_000) } },
  ],
});
const chunk = (owners, ...modules) => ({
  ownerEntries: owners.reduce((bits, owner) => bits | (1n << BigInt(owner)), 0n),
  modules: new Set(modules),
});
const shapeOf = (chunks) =>
  chunks.map(({ ownerEntries, modules }) => [
    ownerEntries.toString(2),
    Array.from(modules, ({ path }) => path).sort(),
  ]);

test('small scripts that the same pages need become one', () => {
  const merged = merging.mergeSmallChunks([
    chunk([1, 2], moduleOf('a', 500)),
    chunk([1, 2, 3], moduleOf('b', 300)),
    chunk([4], moduleOf('c', 100)),
  ]);
  assert.deepEqual(shapeOf(merged), [
    ['1110', ['a', 'b']],
    ['10000', ['c']],
  ]);
});

test('a page does not load a large script of others to save a request', () => {
  const chunks = [chunk([1, 2], moduleOf('large', 900_000)), chunk([2, 3], moduleOf('small', 200))];
  assert.deepEqual(shapeOf(merging.mergeSmallChunks(chunks)), shapeOf(chunks));
});

test('every module stays in exactly one script, and no two scripts have the same pages', () => {
  const chunks = Array.from({ length: 60 }, (_, index) =>
    chunk(
      [0, 1, 2, 3, 4, 5].filter((owner) => ((index + 1) >> owner) & 1),
      moduleOf(`m${index}`, 700 * index),
    ),
  );
  const merged = shapeOf(merging.mergeSmallChunks(chunks));
  assert.ok(merged.length < 20);
  assert.deepEqual(
    merged.flatMap(([, paths]) => paths).sort(),
    chunks.flatMap(({ modules }) => Array.from(modules, ({ path }) => path)).sort(),
  );
  assert.equal(new Set(merged.map(([owners]) => owners)).size, merged.length);
});

test('the order of the scripts does not change the result', () => {
  const chunks = [
    chunk([1, 2], moduleOf('a', 500)),
    chunk([2, 3], moduleOf('b', 500)),
    chunk([1, 3], moduleOf('c', 500)),
  ];
  assert.deepEqual(
    shapeOf(merging.mergeSmallChunks(chunks)),
    shapeOf(merging.mergeSmallChunks(chunks.toReversed())),
  );
});

const react = ['/code/node_modules/react/index.js', '/code/node_modules/react/jsx.js'];

test('a new file changes only the numbers of its own folder', () => {
  const before = numbering.lastingIds('/code');
  const after = numbering.lastingIds('/code');
  const kept = ['/code/app/pages/home.tsx', '/code/node_modules/@scope/name/lib/a.js', ...react];
  const old = kept.map(before);
  after('/code/app/new/first.tsx');
  assert.deepEqual(kept.map(after), old);
  assert.equal(new Set(old).size, kept.length);
  assert.deepEqual(kept.map(before), old);
});

test('the modules of one package follow each other', () => {
  const id = numbering.lastingIds('/code');
  const [first, second] = react.map(id);
  assert.equal(second, first + 1);
});

test('a package with too many modules stops the build', () => {
  const id = numbering.lastingIds('/code');
  const fill = () => {
    for (let index = 0; index <= 1_000; index += 1) id(`/code/node_modules/large/${index}.js`);
  };
  assert.throws(fill, /node_modules\/large has too many modules/);
});
