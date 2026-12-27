import assert from 'node:assert/strict';
import { test } from 'node:test';

import { conclude } from './report.mjs';

const stages = [[{ name: 'install' }], [{ name: 'lint' }, { name: 'android' }]];
const complete = {
  passed: ['install', 'lint', 'clean'],
  failed: [],
  skipped: ['android'],
  untouched: [],
  byChance: [],
  onlyAlone: [],
};
const outcome = (results, more) =>
  conclude({ ...complete, ...results }, { stages, tree: 'abc', ...more });

test('a run passes when every check passed or was not needed', () => {
  assert.deepEqual(outcome({}), {
    passes: true,
    line: 'VERIFY PASSED for tree abc: 3 checks, not needed: android',
  });
});

test('a check without a result fails the run', () => {
  assert.deepEqual(outcome({ skipped: [] }), {
    passes: false,
    line: 'VERIFY FAILED: without a result: android',
  });
});

test('a failure, a problem and a missing tree each fail the run', () => {
  assert.equal(outcome({ failed: ['lint'] }).line, 'VERIFY FAILED: lint');
  assert.equal(outcome({}, { problem: 'it broke' }).line, 'VERIFY FAILED: it broke');
  assert.match(outcome({}, { tree: undefined }).line, /^VERIFY FAILED/);
});
