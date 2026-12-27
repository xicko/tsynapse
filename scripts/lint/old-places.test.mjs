import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

const mostOldPlaces = 277;
const mostCasts = 18;
const lists = ['apps/mobile', 'packages/ui'].map((folder) =>
  JSON.parse(readFileSync(new URL(`../../${folder}/eslint-suppressions.json`, import.meta.url))),
);
const places = lists.flatMap((list) => Object.values(list)).flatMap((file) => Object.entries(file));

const isValue = (rule) => rule.startsWith('design/');
const isCast = (rule) => rule === 'no-restricted-syntax';
const sumOf = (belongs) =>
  places.reduce((total, [rule, { count }]) => total + (belongs(rule) ? count : 0), 0);

test('the list of old bare values only gets shorter', () => {
  const sum = sumOf(isValue);
  assert.ok(
    sum <= mostOldPlaces,
    `${sum} old places are listed, at most ${mostOldPlaces} may be. Repair the new one instead of listing it.`,
  );
});

test('the list of casts that end the type check only gets shorter', () => {
  const sum = sumOf(isCast);
  assert.ok(
    sum <= mostCasts,
    `${sum} casts are listed, at most ${mostCasts} may be. Give the new one its real type instead of listing it.`,
  );
});

test('the list holds nothing but old bare values and casts', () => {
  const others = places.map(([rule]) => rule).filter((rule) => !isValue(rule) && !isCast(rule));
  assert.deepEqual(others, []);
});
