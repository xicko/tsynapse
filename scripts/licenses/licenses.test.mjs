import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { worksInAppImage } from './appimage.mjs';
import { partsOfProgram } from './cargo.mjs';
import { describeWorks } from './document.mjs';
import { onceEach, partsInside, worksInArchives, worksInList, worksInParts } from './inside.mjs';
import { librariesIn, worksInAndroid } from './maven.mjs';
import { worksInIphone } from './pods.mjs';
import { partsNamedIn, worksInReactNative } from './react-native.mjs';
import { standardTexts, textsIn, textsUpTo } from './texts.mjs';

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

test('the AppImage brings each text to which the notices of its libraries point', () => {
  const [libraries, ...others] = worksInAppImage('x86_64-unknown-linux-gnu');
  assert.deepEqual(others, []);
  const texts = standardTexts(libraries.terms);
  assert.equal(texts.length, libraries.terms.split(' / ').length);
  assert.match(describeWorks([libraries]), /GNU LESSER GENERAL PUBLIC LICENSE/i);
  assert.deepEqual(worksInAppImage('aarch64-apple-darwin'), []);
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
  const found = { libraries: [{ ...library, licenses: ['mit', 'sdk'] }], licenses };
  const works = worksInAndroid(found, new Set(['a:b', 'a:b-jvm']));
  assert.deepEqual(works, [
    {
      name: 'a:b',
      version: '1',
      terms: 'MIT AND Terms of the SDK',
      source: 'https://b.test',
      texts: ['free', 'Terms of the SDK: https://sdk.test'],
    },
  ]);
  assert.throws(() => worksInAndroid(found, new Set(['a:b', 'a:c-android'])), /for a:c-android in/);
  assert.throws(() => worksInAndroid(found, new Set()), /names no library/);
  const bare = { libraries: [{ ...library, licenses: [] }], licenses };
  assert.throws(() => worksInAndroid(bare, new Set(['a:b'])), /a:b .* names no license/);
});

test('an Android library whose license brings no text gets the standard one', () => {
  const licenses = { bsd: { name: 'BSD', spdxId: 'BSD-3-Clause', url: 'https://bsd.test' } };
  const library = { uniqueId: 'a:b', artifactVersion: '1', licenses: ['bsd'] };
  const [{ texts }] = worksInAndroid({ libraries: [library], licenses }, new Set(['a:b']));
  assert.match(texts[0], /^Copyright \(c\) [\s\S]+Neither the name of the copyright holder/);
});

test('the report of Gradle tells which libraries are in the Android app', () => {
  const report = String.raw`
releaseRuntimeClasspath - Runtime classpath of /release.
+--- project :expo
|    +--- one.test:plain:1.0
|    |    \--- one.test:newer:1.0 -> 1.2 (*)
|    \--- one.test:own:2.0 -> project :own
+--- two.test:old-name:+ -> two.test:new-name:3.0
\--- two.test:no-version -> 4.0

(*) - Indicates repeated occurrences of a transitive dependency subtree.
`;
  const names = ['one.test:plain', 'one.test:newer', 'two.test:new-name', 'two.test:no-version'];
  assert.deepEqual([...librariesIn(report)], names);
});

test('every C++ library that this React Native has built in brings its license', () => {
  const works = worksInReactNative(fileURLToPath(new URL('../..', import.meta.url)));
  assert.ok(works.some(({ name, version }) => name === 'Folly' && /^\d{4}\./.test(version)));
  for (const { name, texts } of works) assert.ok(texts[0].length > 1000, name);
});

test('a C++ library without a known license stops the release', () => {
  const versions = (line) =>
    `# Others\nokio = "2"\n# Native Dependencies\n${line}\n\n[libraries]\n`;
  assert.deepEqual(partsNamedIn(versions('boost="1_83_0"')), [
    {
      key: 'boost',
      name: 'Boost',
      version: '1.83.0',
      terms: 'BSL-1.0',
      source: 'https://github.com/boostorg/boost',
    },
  ]);
  assert.throws(() => partsNamedIn(versions('newcomer = "1"')), /no license for "newcomer = "1""/);
  assert.throws(() => partsNamedIn('[versions]\nokio = "2"\n'), /does not name/);
});

test('a pod brings its own text, the text of its file, or the name of its license', (t) => {
  const folder = folderWith(t, { LICENSE: 'from the file\n' });
  const pod = { version: '1', source: 'https://pod.test' };
  const works = worksInIphone([
    { ...pod, name: 'spoken', license: { type: 'MIT', text: 'own text' } },
    { ...pod, name: 'filed', license: { type: 'BSD' }, file: join(folder, 'LICENSE') },
    { ...pod, name: 'bare', license: { type: 'Apache License, Version 2.0' }, file: null },
  ]);
  assert.deepEqual(
    works.map(({ name, terms, texts }) => [name, terms, texts]),
    [
      ['spoken', 'MIT', ['own text']],
      ['filed', 'BSD', ['from the file']],
      ['bare', 'Apache-2.0', []],
    ],
  );
  assert.throws(() => worksInIphone([]), /names no library/);
  assert.throws(() => worksInIphone([{ ...pod, name: 'silent' }]), /silent .* names no license/);
});

test('what is built into a library of Android is named with its text', () => {
  const names = ['com.squareup.zstd:zstd-kmp-android', 'org.aomedia.avif.android:avif', 'a:b'];
  const parts = partsInside(new Set(names));
  assert.deepEqual(parts, ['dav1d', 'libavif', 'libcxx', 'libyuv', 'zstd']);
  const works = worksInParts(fileURLToPath(new URL('../..', import.meta.url)), parts);
  assert.ok(works.every(({ name, terms, texts: [text] }) => name && terms && text.length > 500));
  assert.deepEqual(partsInside(new Set()), ['libcxx']);
});

test('the list of a library of Google is cut by bytes and not by letters', () => {
  const texts = Buffer.from('Größe\nsecond');
  const places = JSON.stringify({ One: { start: 0, length: 7 }, Two: { start: 8, length: 6 } });
  assert.deepEqual(worksInList(places, texts), [
    { name: 'One', texts: ['Größe'] },
    { name: 'Two', texts: ['second'] },
  ]);
});

test('a work that several libraries list comes once, with its longest text', () => {
  const kotlin = (text) => ({ name: 'Kotlin', texts: [text] });
  assert.deepEqual(onceEach([kotlin('short'), kotlin('the longer one')]), [
    kotlin('the longer one'),
  ]);
});

test('without the libraries of Gradle the build stops instead of naming nothing', () => {
  const library = { uniqueId: 'a:b', artifactVersion: '1' };
  assert.throws(() => worksInArchives([library], '/nowhere'), /has no library of the Android app/);
});
