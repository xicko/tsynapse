import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

const mostEmptyLists = 39;
const list = JSON.parse(
  readFileSync(new URL('../../apps/mobile/eslint-suppressions.json', import.meta.url)),
);
const places = Object.values(list).flatMap((file) => Object.entries(file));

test('the list of lists that hide a failure only gets shorter', () => {
  const sum = places.reduce((total, [, { count }]) => total + count, 0);
  assert.ok(
    sum <= mostEmptyLists,
    `${sum} places are listed, at most ${mostEmptyLists} may be. Tell what is missing in the new one instead of listing it.`,
  );
});

test('nothing else but these lists is an exception', () => {
  const others = places
    .map(([rule]) => rule)
    .filter((rule) => rule !== 'queries/empty-for-missing');
  assert.deepEqual(others, []);
});
