import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { cpSync, mkdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { newProject } from './verify/testing/project.mjs';
import { withoutRepository } from './verify/tools.mjs';

const program = fileURLToPath(new URL('check-commit.mjs', import.meta.url));

function run(folder, ...given) {
  const { status, stderr } = spawnSync(process.execPath, [program, ...given], {
    cwd: folder,
    env: withoutRepository(process.env),
    encoding: 'utf8',
  });
  return { passes: status === 0, says: stderr.trim() };
}

const title = (text) => run('.', '--title', text);

const address = '1+someone@users.noreply.github.com';

async function newCheck(t) {
  const project = await newProject(t);
  project.git('config', 'user.email', address);
  const file = join(project.outside, 'message');
  return {
    ...project,
    check(message) {
      writeFileSync(file, message);
      return run(project.folder, '--file', file);
    },
  };
}

test('accepts the commit format', () => {
  assert.ok(title('feat(server): add the health route').passes);
  assert.ok(title("Merge branch 'main' into feat/x").passes);
  assert.ok(title('fix(server): a title alone needs no reason').passes);
});

test('rejects other commit formats and attribution', () => {
  assert.match(title('feat: add the health route').says, /expected "type\(scope\).*feat, fix, /);
  assert.match(title(`feat(server): ${'x'.repeat(101)}`).says, /over 100 characters/);
  assert.match(title('feat(server): x\n\nCo-Authored-By: someone').says, /attribution/);
});

test('a repair says why, and a new part may stay without', async (t) => {
  const { check } = await newCheck(t);
  assert.ok(check('feat(server): add the health route').passes);
  assert.ok(check('fix(push): keep a message\n\nThe service drops it after 28 days.').passes);
  assert.ok(check('Revert "feat(x): y"\n\nThis reverts commit 1234567.\n\nIt broke z.').passes);
  assert.ok(check("Merge branch 'main' into feat/x").passes);
  for (const silent of [
    'fix(push): keep a message',
    'perf(push): send less',
    'refactor(push): split it',
    'feat(push)!: take the old way out',
    'fix(push): keep a message\n\nRefs: #12',
    'fix(push): keep a message\n\n# Please enter the commit message\n',
    'fix(push): keep a message\n\n# ------------------------ >8 ------------------------\ndiff --git a b',
    'Revert "feat(x): y"\n\nThis reverts commit 1234567.',
  ]) {
    assert.match(check(silent).says, /says why\. Write one to three sentences/, silent);
  }
});

test('takes only keys that somebody searches for', async (t) => {
  const { check, git } = await newCheck(t);
  const commit = git('rev-parse', '--short=12', 'HEAD');
  const all = `Refs: #12, #13\nFixes: ${commit}\nUpstream: https://example.com/issues/1`;
  const begin = 'fix(push): keep a message\n\nIt was lost.\n\n';
  assert.deepEqual(check(begin + all), { passes: true, says: '' });
  assert.ok(check(`${begin}Signed-off-by: Somebody <somebody@example.com>`).passes);
  for (const [text, reason] of [
    ['Tested: on a phone', /"Tested:" is no key here/],
    ['Refs: 12', /write it like "Refs: #12", not "Refs: 12"/],
    ['Fixes: 4be1f0a', /write it like "Fixes: 4be1f0a92c3d"/],
    ['Fixes: 4be1f0a92c3d', /names no commit below this one/],
    ['Upstream: a page', /write it like "Upstream: https/],
    ['Refs: #12\n\nMore words.', /"Refs: #12" is not read as a key/],
    ['Refs #12', /"Refs #12" is not read as a key/],
    ['Closes #12', /"Closes: #12" belongs into the pull request/],
  ]) {
    assert.match(check(begin + text).says, reason, text);
  }
});

test('takes only a masked address', async (t) => {
  const { check, git } = await newCheck(t);
  const message = 'feat(server): add the health route';
  assert.ok(check(message).passes);
  git('config', 'committer.email', 'someone@example.com');
  assert.match(check(message).says, /is not a masked one, and what is pushed stays public/);
  assert.doesNotMatch(check(message).says, /someone@example/);
  assert.match(check("Merge branch 'main' into feat/x").says, /is not a masked one/);
});

test('commits from before this rule stay as they are', async (t) => {
  const { folder, git, write } = await newCheck(t);
  const commit = (name) => {
    write(name, name);
    git('add', '--all');
    git('commit', '--quiet', '--message', `fix(tools): repair ${name}`);
    return git('rev-parse', '--short', 'HEAD');
  };
  commit('one.txt');
  mkdirSync(join(folder, 'scripts'));
  cpSync(program, join(folder, 'scripts/check-commit.mjs'));
  const later = commit('two.txt');
  const range = () => run(folder, '--range', 'origin/main..HEAD');
  assert.equal(range().passes, false);
  assert.match(
    range().says,
    new RegExp(`^${later}: a fix says why[^\\n]*\\nTo change the last commit: `, 'm'),
  );
  git('config', 'user.email', 'someone@example.com');
  const last = commit('three.txt');
  assert.match(range().says, new RegExp(`${last}: the address of the author`));
});
