import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

const mostCasts = 18;
const lists = ['apps/mobile', 'packages/ui'].map((folder) =>
  JSON.parse(readFileSync(new URL(`../../${folder}/eslint-suppressions.json`, import.meta.url))),
);
const places = lists.flatMap((list) => Object.values(list)).flatMap((file) => Object.entries(file));

const isCast = ([rule]) => rule === 'no-restricted-syntax';

test('the list of casts that end the type check only gets shorter', () => {
  const sum = places.filter(isCast).reduce((total, [, { count }]) => total + count, 0);
  assert.ok(
    sum <= mostCasts,
    `${sum} casts are listed, at most ${mostCasts} may be. Give the new one its real type instead of listing it.`,
  );
});

test('no bare value is listed, and nothing else but these casts', () => {
  const others = places.filter((place) => !isCast(place)).map(([rule]) => rule);
  assert.deepEqual(others, []);
});
