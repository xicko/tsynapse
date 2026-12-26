import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { partsOfProgram } from './cargo.mjs';
import { describeWorks } from './document.mjs';
import { worksInAndroid } from './maven.mjs';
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

test('a crate that only builds or tests the desktop app is not a part of it', () => {
  const needs = (pkg, ...kinds) => ({ pkg, dep_kinds: kinds.map((kind) => ({ kind })) });
  const nodes = [
    { id: 'app', deps: [needs('window', null), needs('compiler', 'build'), needs('trial', 'dev')] },
    { id: 'window', deps: [needs('pixels', 'build', null)] },
    { id: 'pixels', deps: [needs('window', null)] },
    { id: 'compiler', deps: [needs('parser', null)] },
    { id: 'trial', deps: [] },
    { id: 'parser', deps: [] },
  ];
  assert.deepEqual([...partsOfProgram({ nodes, root: 'app' })], ['window', 'pixels']);
});

test('an Android library brings the text of its license, or the address of it', () => {
  const licenses = {
    mit: { name: 'MIT License', spdxId: 'MIT', url: 'https://mit.test', content: 'free\n' },
    sdk: { name: 'Terms of the SDK', url: 'https://sdk.test' },
  };
  const library = { uniqueId: 'a:b', artifactVersion: '1', website: 'https://b.test' };
  const works = worksInAndroid({ libraries: [{ ...library, licenses: ['mit', 'sdk'] }], licenses });
  assert.deepEqual(works, [
    {
      name: 'a:b',
      version: '1',
      terms: 'MIT AND Terms of the SDK',
      source: 'https://b.test',
      texts: ['free', 'Terms of the SDK: https://sdk.test'],
    },
  ]);
  assert.throws(() => worksInAndroid({ libraries: [], licenses }), /names no library/);
});
