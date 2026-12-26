import assert from 'node:assert/strict';
import { existsSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { newProject } from '../verify/testing/project.mjs';
import { removeBranch } from './branch.mjs';

async function newBranch(t, { isMerged = true } = {}) {
  const { commit, folder, git } = await newProject(t);
  commit('.gitignore', '.worktrees/\n');
  const place = join(folder, '.worktrees', 'change');
  const file = join(place, 'new.txt');
  git('worktree', 'add', '--quiet', '-b', 'change', place);
  writeFileSync(file, 'new');
  git('-C', place, 'add', '--all');
  git('-C', place, 'commit', '--quiet', '--message', 'feat(tools): add something');
  if (isMerged) git('merge', '--quiet', '--no-ff', '--message', 'merge', 'change');
  return {
    ...{ file, folder, git, place },
    remove: (branch = 'change') =>
      removeBranch({
        ...{ branch, commit: git('rev-parse', 'main') },
        git: async (...given) => git(...given),
      }),
    isThere: () => git('branch', '--list', 'change') !== '',
  };
}

test('a merged branch without a folder goes', async (t) => {
  const branch = await newBranch(t);
  branch.git('worktree', 'remove', branch.place);
  assert.equal(await branch.remove(), 'the branch change is removed here');
  assert.equal(branch.isThere(), false);
  assert.equal(await branch.remove(), undefined);
});

test('a merged branch stays with the folder in which an agent rests', async (t) => {
  const branch = await newBranch(t);
  assert.equal(
    await branch.remove(),
    `the branch change stays here: it is checked out in ${branch.place}`,
  );
  assert.equal(branch.isThere(), true);
  assert.equal(existsSync(branch.file), true);
  assert.equal(branch.git('-C', branch.place, 'rev-parse', '--abbrev-ref', 'HEAD'), 'change');
});

test('a branch that is checked out in the repository itself stays', async (t) => {
  const branch = await newBranch(t);
  assert.match(await branch.remove('main'), /it is checked out in /);
});

test('a branch with commits that are not merged stays', async (t) => {
  const branch = await newBranch(t, { isMerged: false });
  branch.git('worktree', 'remove', branch.place);
  assert.match(await branch.remove(), /commits that are not merged/);
  assert.equal(branch.isThere(), true);
});

test('a branch is not taken for another whose name begins like it', async (t) => {
  const branch = await newBranch(t);
  branch.git('worktree', 'remove', branch.place);
  branch.git('branch', '--move', 'change', 'change/first');
  assert.equal(await branch.remove(), undefined);
  assert.notEqual(branch.git('branch', '--list', 'change/first'), '');
});
