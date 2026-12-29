import assert from 'node:assert/strict';
import { test } from 'node:test';

import { patienceAt } from './patience.js';

test('a busy computer and one of strangers get more time, and it has an end', () => {
  assert.deepEqual(patienceAt(0.2, false), { wait: 20_000, test: 80_000 });
  assert.deepEqual(patienceAt(2.5, false), { wait: 50_000, test: 200_000 });
  assert.deepEqual(patienceAt(0.2, true), { wait: 60_000, test: 240_000 });
  assert.deepEqual(patienceAt(80, true), { wait: 120_000, test: 480_000 });
});
