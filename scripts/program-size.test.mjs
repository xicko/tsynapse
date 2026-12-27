import assert from 'node:assert/strict';
import { test } from 'node:test';

import { growthOf } from './program-size.mjs';

const known = { 'linux/amd64': 35.9 };

test('a program may grow a little, and shrink', () => {
  assert.equal(growthOf('linux/amd64', 37_800_000, known), undefined);
  assert.equal(growthOf('linux/amd64', 20_000_000, known), undefined);
});

test('a program that grew by more than 2 MB is named with both sizes', () => {
  assert.equal(
    growthOf('linux/amd64', 38_000_000, known),
    'tsyn for linux/amd64 was 35.9 MB and is 38.0 MB now',
  );
});

test('a program for a new system needs its size', () => {
  assert.equal(
    growthOf('linux/riscv64', 33_000_000, known),
    'tsyn for linux/riscv64 has no size there yet',
  );
});
