import assert from 'node:assert/strict';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { conclude, openReport } from './report.mjs';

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

test('the reason of a failed test is not lost behind the printed screen', async (t) => {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-report-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  const log = join(folder, 'apps-test.log');
  const screen = Array.from({ length: 80 }, () => '      \u001b[36m<View>\u001b[39m');
  writeFileSync(log, ['Unable to find an element', '', ...screen, '', '> 24 | expect'].join('\n'));
  const said = [];
  await openReport((text) => said.push(text)).fail('apps-test', ['exit code 1'], { log });
  assert.match(said.join(''), /\| Unable to find an element\n[ |\n]+> 24 \| expect\n/);
  assert.doesNotMatch(said.join(''), /<View>/);
});
