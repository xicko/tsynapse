import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { describeWorks } from './document.mjs';
import { textsIn, textsUpTo } from './texts.mjs';

function folderWith(t, files) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-licenses-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  for (const [name, text] of Object.entries(files)) {
    mkdirSync(join(folder, name, '..'), { recursive: true });
    writeFileSync(join(folder, name), text);
  }
  return folder;
}

test('every text about rights is taken, and no source file', (t) => {
  const folder = folderWith(t, {
    'LICENSE-MIT': 'one\r\nline\r\n',
    'license_test.go': 'package none',
    'NOTICE.txt': 'two',
    'copying.go': 'package none',
    'licenses/other': 'a folder',
    'README.md': 'nothing',
  });
  assert.deepEqual(textsIn(folder), ['one\nline', 'two']);
});

test('a part of a library with terms of its own is found below it', (t) => {
  const top = folderWith(t, { LICENSE: 'all', 'part/LICENSE': 'part', 'part/deep/a.go': '' });
  assert.deepEqual(textsUpTo(top, join(top, 'part', 'deep')), ['part']);
  assert.deepEqual(textsUpTo(top, top), []);
});

test('the same text stands once below all who use it', () => {
  const text = describeWorks([
    { name: 'two', version: '2', texts: ['shared'] },
    { name: 'one', version: '1', terms: 'MIT', source: 'https://one.test', texts: ['shared'] },
  ]);
  assert.match(text, /^-+\none 1 \(MIT\) https:\/\/one\.test\ntwo 2\n\nshared\n$/);
});

test('a package without a text gets the standard one of each license it names', () => {
  const text = describeWorks([{ name: 'bare', version: '1', terms: '(MIT OR ISC)', texts: [] }]);
  assert.match(text, /MIT License/);
  assert.match(text, /ISC License/);
  assert.match(describeWorks([{ name: 'odd', version: '1', texts: [] }]), /brings no text/);
});
