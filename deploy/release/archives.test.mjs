import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, readdirSync, rmSync, utimesSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { forgetOldReleases } from './archives.mjs';

test('the archives of the last two releases stay, and nothing else is touched', async (t) => {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-archives-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  const write = (name, day) => {
    writeFileSync(join(folder, name), name);
    utimesSync(join(folder, name), day, day);
  };
  write('tsynapse-9.tar.gz', 1);
  write('tsynapse-1.tar.gz', 2);
  write('tsynapse-2.tar.gz', 3);
  write('tsynapse-macos-9.tar.gz', 1);
  write('tsynapse-macos-1.tar.gz', 2);
  write('tsynapse-macos-7.tar.gz', 3);
  write('notes.tar.gz', 0);
  for (const name of ['github-9', 'github-2', 'github-7', 'tsynapse-9']) {
    mkdirSync(join(folder, name));
    writeFileSync(join(folder, name, 'tsyn'), name);
  }
  assert.deepEqual((await forgetOldReleases(folder)).sort(), [
    'github-9',
    'tsynapse-9.tar.gz',
    'tsynapse-macos-9.tar.gz',
  ]);
  assert.deepEqual(readdirSync(folder).sort(), [
    'github-2',
    'github-7',
    'notes.tar.gz',
    'tsynapse-1.tar.gz',
    'tsynapse-2.tar.gz',
    'tsynapse-9',
    'tsynapse-macos-1.tar.gz',
    'tsynapse-macos-7.tar.gz',
  ]);
  assert.deepEqual(await forgetOldReleases(folder), []);
});
