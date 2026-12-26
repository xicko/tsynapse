import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

const mostOldPlaces = 627;
const lists = ['apps/mobile', 'packages/ui'].map((folder) =>
  JSON.parse(readFileSync(new URL(`../../${folder}/eslint-suppressions.json`, import.meta.url))),
);
const places = lists.flatMap((list) => Object.values(list)).flatMap((file) => Object.entries(file));

test('the list of old bare values only gets shorter', () => {
  const sum = places.reduce((total, [, { count }]) => total + count, 0);
  assert.ok(
    sum <= mostOldPlaces,
    `${sum} old places are listed, at most ${mostOldPlaces} may be. Repair the new one instead of listing it.`,
  );
});

test('the list holds nothing but old bare values', () => {
  const others = places.map(([rule]) => rule).filter((rule) => !rule.startsWith('design/'));
  assert.deepEqual(others, []);
});
