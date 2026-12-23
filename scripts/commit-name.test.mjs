import assert from 'node:assert/strict';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { commitName } from './commit-name.cjs';

test('a version starts with the day of its commit', () => {
  assert.match(commitName(), /^20\d\d-\d\d-\d\d-[0-9a-f]{12}$/);
});

test('a copy without Git has no version', (t) => {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-commit-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  assert.equal(commitName(folder), undefined);
});
