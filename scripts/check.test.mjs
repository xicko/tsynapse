import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import { test } from 'node:test';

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

const title = (text) =>
  spawnSync('node', ['scripts/check-commit.mjs', '--title', text], { encoding: 'utf8' }).status;

test('accepts the commit format', () => {
  assert.equal(title('feat(server): add the health route'), 0);
  assert.equal(title("Merge branch 'main' into feat/x"), 0);
});

test('rejects other commit formats and attribution', () => {
  assert.equal(title('feat: add the health route'), 1);
  assert.equal(title(`feat(server): ${'x'.repeat(101)}`), 1);
  assert.equal(title('feat(server): x\n\nCo-Authored-By: someone'), 1);
});

test('the repository passes its own check', () => {
  execFileSync('node', ['scripts/check-comments.mjs']);
});
