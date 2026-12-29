import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const script = fileURLToPath(new URL('./check-start.mjs', import.meta.url));
const untilItShows = [];
const nothingComes = ['300'];

function check(program, patience = untilItShows) {
  const root = mkdtempSync(join(tmpdir(), 'tsynapse-start-'));
  try {
    writeFileSync(join(root, 'index.html'), '<body><script src="/app.js"></script></body>');
    writeFileSync(join(root, 'app.js'), program);
    const { status, stderr } = spawnSync(process.execPath, [script, root, ...patience], {
      encoding: 'utf8',
    });
    return { status, stderr };
  } finally {
    rmSync(root, { recursive: true });
  }
}

const everyText = "'No devices yet, No notifications yet, No agents yet, No files yet'";

test('an app that shows what the hub answered passes', () => {
  const program = `
    const { signal } = new AbortController();
    fetch('/api/v1/devices', { signal })
      .then((response) => response.json())
      .then(({ items }) => { document.body.append(items.length === 0 ? ${everyText} : ''); });
  `;
  assert.deepEqual(check(program), { status: 0, stderr: '' });
});

test('an app that stops says on which page and why', () => {
  const { status, stderr } = check(
    "document.body.append('This screen stopped working'); throw new Error('Missing theme.');",
  );
  assert.equal(status, 1);
  assert.match(stderr, /\/devices does not start/);
  assert.match(stderr, /This screen stopped working/);
  assert.match(stderr, /Missing theme\./);
});

test('an app that shows nothing fails', () => {
  assert.match(check('', nothingComes).stderr, /\/storage does not start: it lacks "No files yet"/);
});
