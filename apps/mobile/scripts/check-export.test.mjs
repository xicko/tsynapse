import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const script = fileURLToPath(new URL('./check-export.mjs', import.meta.url));
const page = '<script src="/_expo/static/js/web/entry-1.js" defer></script>';
const entry = '_expo/static/js/web/entry-1.js';
const image = 'assets/packages/ui/icon.1f.png';

function check(files) {
  const root = mkdtempSync(join(tmpdir(), 'tsynapse-export-'));
  try {
    for (const [path, text] of Object.entries(files)) {
      mkdirSync(dirname(join(root, path)), { recursive: true });
      writeFileSync(join(root, path), text);
    }
    const { status, stderr } = spawnSync(process.execPath, [script, root], { encoding: 'utf8' });
    return { status, stderr };
  } finally {
    rmSync(root, { recursive: true });
  }
}

test('a complete export passes', () => {
  const files = { 'index.html': page, [entry]: `uri:"/${image}"`, [image]: '' };
  assert.deepEqual(check(files), { status: 0, stderr: '' });
});

test('an export without a page fails', () => {
  assert.match(check({ [entry]: '' }).stderr, /no index\.html/);
});

test('a page without its script fails', () => {
  assert.match(check({ 'index.html': '<div id="root"></div>' }).stderr, /loads no script/);
  assert.match(check({ 'index.html': page }).stderr, /entry-1\.js, which is missing/);
});

test('a missing asset fails', () => {
  const { status, stderr } = check({ 'index.html': page, [entry]: `uri:"/${image}"` });
  assert.equal(status, 1);
  assert.match(stderr, /icon\.1f\.png, which is missing/);
});

test('an export with the whole icon library fails', () => {
  const icons = (count) => ({ 'index.html': page, [entry]: 'viewBox:"0 0 24 24",'.repeat(count) });
  assert.equal(check(icons(1000)).status, 0);
  assert.match(check(icons(1001)).stderr, /contain 1001 icons/);
});

for (const [name, value] of [
  ['tailnet address', ['100', '101', '102', '103'].join('.')],
  ['tailnet name', ['hub', 'example', 'ts', 'net'].join('.')],
  ['path on the build computer', ['', 'Users', 'someone', 'app'].join('/')],
]) {
  test(`a ${name} in the bundle fails`, () => {
    const { status, stderr } = check({ 'index.html': page, [entry]: `"${value}"` });
    assert.equal(status, 1);
    assert.match(stderr, new RegExp(name));
  });
}
