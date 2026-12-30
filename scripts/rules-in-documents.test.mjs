import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { trackedFiles } from './files.mjs';
import { hasRules, problemsOf, rulesIn, testsOf } from './rules-in-documents.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const read = (file) => readFileSync(`${root}${file}`, 'utf8');
const files = trackedFiles();

const exceptions = Object.entries(JSON.parse(read('scripts/rules-without-test.json'))).flatMap(
  ([file, reasons]) =>
    Object.values(reasons).flatMap((starts) => starts.map((start) => ({ file, start }))),
);

test('each rule about security in a document names a test that is there', () => {
  const rules = files.filter(hasRules).flatMap((file) => rulesIn(file, read(file)));
  const known = new Set(files.flatMap((file) => testsOf(file, read)));
  assert.ok(rules.length > 400);
  assert.ok(known.size > 9000);
  assert.deepEqual(problemsOf({ rules, known, exceptions }), []);
});

const page = (text) => rulesIn('docs/security.md', text).map(({ words, tests }) => [words, tests]);

test('a list item, a row and a bold paragraph are rules, and a list of limits is none', () => {
  const text = `# Files

A sentence that only explains.

**A key never leaves.** (\`TestAKeyStays\`)

- **One** thing with \`a.go\`. (\`a name with words\`, \`a_name_in_rust\`)
- Another one
  on two lines.

What it does not stop:

- **Somebody** with root.

| What | Who |
| --- | --- |
| A text | nobody |`;
  assert.deepEqual(page(text), [
    ['A key never leaves. (TestAKeyStays)', ['TestAKeyStays']],
    [
      'One thing with a.go. (a name with words, a_name_in_rust)',
      ['a name with words', 'a_name_in_rust'],
    ],
    ['Another one on two lines.', []],
    ['A text | nobody |', []],
  ]);
});

test('elsewhere only a sentence about what is private is a rule, unless it leads to the security page', () => {
  const text = `- **A list** has pages.
- **Only the owner** reads it.
- It is never stored, as [the page](../security.md#files) says.`;
  const rules = rulesIn('docs/architecture/files.md', text);
  assert.deepEqual(
    rules.map(({ words }) => words),
    ['Only the owner reads it.'],
  );
});

test('a new rule, a test that is gone and an exception that is over are told', () => {
  const file = 'docs/security.md';
  const rules = rulesIn(file, '- New.\n- Tested. (`TestGone`)\n- Known. (`TestThere`)\n- Advice.');
  const known = new Set(['TestThere']);
  const problems = problemsOf({
    rules,
    known,
    exceptions: [
      { file, start: 'Advice' },
      { file, start: 'Known' },
    ],
  });
  assert.deepEqual(problems, [
    'docs/security.md names no test for "New.". Put its name in brackets behind it, or say in scripts/rules-without-test.json why it has none',
    'docs/security.md names "TestGone", no test',
    'docs/security.md has no single rule without a test that begins "Known"',
  ]);
});
