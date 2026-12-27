import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

const mostCasts = 18;
const mostEmptyLists = 39;
const lists = ['apps/mobile', 'packages/ui'].map((folder) =>
  JSON.parse(readFileSync(new URL(`../../${folder}/eslint-suppressions.json`, import.meta.url))),
);
const places = lists.flatMap((list) => Object.values(list)).flatMap((file) => Object.entries(file));

const isCast = ([rule]) => rule === 'no-restricted-syntax';
const isEmptyList = ([rule]) => rule === 'queries/empty-for-missing';
const sumOf = (listed) => listed.reduce((total, [, { count }]) => total + count, 0);

test('the list of casts that end the type check only gets shorter', () => {
  const sum = sumOf(places.filter(isCast));
  assert.ok(
    sum <= mostCasts,
    `${sum} casts are listed, at most ${mostCasts} may be. Give the new one its real type instead of listing it.`,
  );
});

test('the list of lists that hide a failure only gets shorter', () => {
  const sum = sumOf(places.filter(isEmptyList));
  assert.ok(
    sum <= mostEmptyLists,
    `${sum} places are listed, at most ${mostEmptyLists} may be. Tell what is missing in the new one instead of listing it.`,
  );
});

test('no bare value is listed, and nothing else but these casts and lists', () => {
  const others = places
    .filter((place) => !isCast(place) && !isEmptyList(place))
    .map(([rule]) => rule);
  assert.deepEqual(others, []);
});
