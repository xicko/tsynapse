import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';

import { ESLint, Linter } from 'eslint';

import { findSuppressions, known, mayHold } from './suppressions.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));

test('finds a check that is switched off, with its line', () => {
  const off = {
    'View.kt': 'class A\n  @SuppressLint("NewApi")\n  fun b() {}',
    'File.kt': '\n@file:Suppress("DEPRECATION")',
    'Old.java': '\n@SuppressWarnings("unchecked")',
    'all.rs': '\n#![allow(dead_code)]',
    'one.rs': 'mod a;\n#[expect(unused)]\nfn b() {}',
    'some.rs': '\n#[cfg_attr(windows, allow(dead_code))]',
    'layout.xml': '<a\n  tools:ignore="HardcodedText" />',
  };
  for (const [path, source] of Object.entries(off)) {
    assert.ok(mayHold(path));
    assert.deepEqual(findSuppressions(path, source), [
      `${path}:2: switches a check off. Fix what the check found.`,
    ]);
  }
});

test('lets code pass that only looks like it', () => {
  assert.deepEqual(findSuppressions('a.rs', 'let a = b.expect("c"); allow(d);'), []);
  assert.deepEqual(findSuppressions('a.kt', 'val suppressed = Suppressed()'), []);
});

test('lets the list of ESLint only get shorter', () => {
  const path = 'apps/mobile/eslint-suppressions.json';
  const list = (count) =>
    JSON.stringify({ 'a.ts': { rule: { count } }, 'b.ts': { rule: { count: 1 } } });
  assert.deepEqual(findSuppressions(path, list(1), 3), []);
  assert.deepEqual(findSuppressions(path, list(3), 3), [
    `${path}: holds 4 findings, and 3 are known. Fix the new one.`,
  ]);
});

test('the repository passes its own check', () => {
  execFileSync('node', ['scripts/check-suppressions.mjs'], { cwd: root });
  const tracked = execFileSync('git', ['ls-files'], { cwd: root, encoding: 'utf8' }).split('\n');
  assert.deepEqual(
    Object.keys(known).filter((path) => !tracked.includes(path)),
    [],
  );
});

test('lint refuses a cast that ends the type check, except in tests', async () => {
  const faultsOf = async (code, page) => {
    const { languageOptions, rules } = await new ESLint({ cwd: root }).calculateConfigForFile(page);
    const config = {
      files: ['**/*.ts'],
      languageOptions: { parser: languageOptions.parser },
      rules: { 'no-restricted-syntax': rules['no-restricted-syntax'] },
    };
    return new Linter().verify(code, [config], { filename: 'page.ts' }).length;
  };
  const page = 'apps/mobile/src/navigation/fading.tsx';
  assert.equal(await faultsOf('const a = b as never;', page), 1);
  assert.equal(await faultsOf('const a = b as unknown as string;', page), 1);
  assert.equal(await faultsOf('const a = b as unknown; const c = d as const;', page), 0);
  for (const other of ['events/a.test.web.ts', 'testing/a.ts']) {
    assert.equal(await faultsOf('const a = b as never;', `apps/mobile/src/${other}`), 0);
  }
});
