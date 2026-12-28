import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { test } from 'node:test';

import { commentsIn } from './comments.mjs';
import { scanCurly } from './scan-curly.mjs';

const texts = (source, path) =>
  scanCurly(source, path).map(({ start, end }) => source.slice(start, end));

test('finds line and block comments', () => {
  assert.deepEqual(texts('a // b\n/* c */ d', 'x.go'), ['// b', '/* c */']);
});

test('finds comments in Kotlin after literals that look like one', () => {
  const source = `/** a */\nval quote = '"' // b\nval url = "http://\${host}" /* c */`;
  assert.deepEqual(texts(source, 'x.kt'), ['/** a */', '// b', '/* c */']);
});

test('ignores comment markers inside literals', () => {
  assert.deepEqual(texts('u := "http://x"; r := `/* */`; c := \'"\'', 'x.go'), []);
  assert.deepEqual(texts('let u = r#"// "quoted""#; fn f<\'a>(x: &\'a str) {}', 'x.rs'), []);
  assert.deepEqual(texts('val u = """http://x"""', 'x.kt'), []);
});

test('reads Rust as Rust', () => {
  const comments = '//! about\n/// what\nfn f() {} // why\n/* a /* b */ */';
  assert.deepEqual(texts(comments, 'x.rs'), ['//! about', '/// what', '// why', '/* a /* b */']);
  const literals = [
    'let a = b\'"\'; let b = \'"\'; let c = "//";',
    'let d = "\\"//"; let e = \'\\\'\'; let f = "/*";',
    'let g = br#"a"//"#; let h = cr#"b"/*"#; let r#type = "//";',
    '\'outer: loop { break \'outer; } let i = "//";',
  ];
  for (const literal of literals) assert.deepEqual(texts(literal, 'x.rs'), [], literal);
});

const found = (path, source) => commentsIn(path, source).map(({ line, text }) => `${line} ${text}`);

test('finds comments at the end of a line', () => {
  assert.deepEqual(found('x.yml', 'a: b # why\nc: "d # e"'), ['1 # why']);
  assert.deepEqual(found('x.sh', '#!/bin/sh\necho \'a # b\' "$#" ${c#d} # why'), ['2 # why']);
  assert.deepEqual(found('Dockerfile', 'FROM a\nRUN b # why'), ['2 # why']);
  assert.deepEqual(found('x.sql', "SELECT '--' -- why\nFROM a /* b */"), ['1 -- why', '2 /* b */']);
});

test('finds comments in pages, styles, PowerShell and programs without an ending', () => {
  assert.deepEqual(found('x.xml', '<a>\n<!-- b\nc -->\n</a>'), ['2 <!-- b\nc -->']);
  assert.deepEqual(found('x.html', '<style>/* a */</style>'), ['1 /* a */']);
  assert.deepEqual(found('x.css', 'a { color: red; /* b */ }'), ['1 /* b */']);
  assert.deepEqual(found('x.ps1', '$a = 1 # b\n<# c #>'), ['1 # b', '2 <# c #>']);
  assert.deepEqual(found('bin/tool', '#!/bin/sh\n# a'), ['2 # a']);
  assert.deepEqual(found('x.nsh', 'StrCpy $0 "a" ; b\n# c'), ['1 ; b', '2 # c']);
  assert.deepEqual(found('x.tsx', 'const a = <b>{/* c */}</b>;'), ['1 /* c */']);
});

test('finds comments in settings, queries, scripts of pages and patches', () => {
  assert.deepEqual(found('x.mts', 'type A = 1; // a'), ['1 // a']);
  assert.deepEqual(found('x.jsonc', '{ "a": "//", // b\n/* c */ }'), ['1 // b', '2 /* c */']);
  assert.deepEqual(found('go.mod', 'require a v1 // indirect\nrequire b v1 // c'), ['2 // c']);
  assert.deepEqual(found('a.yml', 'uses: a/b@0f # v1.2.3\nuses: a/b@0f # newest'), ['2 # newest']);
  assert.deepEqual(found('x.graphql', '{ a(b: "#") { c } }#d'), ['1 #d']);
  assert.deepEqual(found('.npmrc', 'a=b ; c\n# d'), ['1 ; c', '2 # d']);
  for (const path of ['x.conf', '.gitattributes', '.husky/pre-push']) {
    assert.deepEqual(found(path, 'a\n# b'), ['2 # b'], path);
  }
  assert.deepEqual(found('x.md', '`<!-- a -->`\n```\n<!-- b -->\n```\n<!-- c -->'), [
    '5 <!-- c -->',
  ]);
  const page = '<a href="//b">c</a>\n<script>\nd("//e") // f\n/* g */</script>';
  assert.deepEqual(found('x.html', page), ['3 // f', '4 /* g */']);
  const patch =
    '--- a/x.js\n+++ b/x.js\n@@ -1 +1,2 @@\n // a\n+b(c, // d\n--- a/y.sh\n+++ b/y.sh\n+# e';
  assert.deepEqual(found('x.patch', patch), ['5 // d', '8 # e']);
});

test('does not know a new kind of file', () => {
  assert.equal(commentsIn('x.new', 'a'), undefined);
});

test('the version behind an action is no comment, because Dependabot keeps it right', () => {
  const step = '- uses: a/b@0123456789abcdef0123456789abcdef01234567';
  assert.deepEqual(found('x.yml', `${step} # v6.1.0`), []);
  assert.deepEqual(found('x.yml', `${step} # v6.1.0, the last good one`), [
    '1 # v6.1.0, the last good one',
  ]);
});

test('lets instructions for tools pass, but no words behind them', () => {
  assert.deepEqual(found('x.sql', '-- +goose Up\n-- name: GetNote :one'), []);
  assert.deepEqual(found('x.go', '//go:build linux'), []);
  const reasons = '-- +goose Up because\n-- name: GetNote :one because';
  assert.deepEqual(
    found('x.sql', reasons),
    reasons.split('\n').map((text, at) => `${at + 1} ${text}`),
  );
});

test('the repository passes its own check', () => {
  execFileSync('node', ['scripts/check-comments.mjs']);
});
