import assert from 'node:assert/strict';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { checkContracts } from './check.mjs';

test('the last release still works with both contracts', () => {
  const { broken = [] } = checkContracts(fileURLToPath(new URL('../..', import.meta.url)));
  assert.equal(broken.join('\n'), '');
});
