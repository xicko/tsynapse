import assert from 'node:assert/strict';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, test } from 'node:test';

import { openCacheKeys } from './cache-key.js';

const roots = [];

afterEach(() => {
  for (const root of roots.splice(0)) rmSync(root, { recursive: true });
});

function makeWorktree(lock = 'react 19') {
  const root = mkdtempSync(join(tmpdir(), 'worktree-'));
  roots.push(root);
  writeFileSync(join(root, 'pnpm-lock.yaml'), lock);
  writeFileSync(join(root, 'babel.config.js'), 'module.exports = {};');
  const given = { config: { rootDir: root }, configString: `{"rootDir":"${root}"}` };
  return { root, given, file: join(root, 'node_modules/react/index.js') };
}

const keyIn = ({ root, given, file }, source = 'react') =>
  openCacheKeys(root).keyOf(source, file, given);

test('two worktrees with the same files share what is compiled', () => {
  assert.equal(keyIn(makeWorktree()), keyIn(makeWorktree()));
});

test('another version, source or setting is compiled again', () => {
  const worktree = makeWorktree();
  const key = keyIn(worktree);

  assert.notEqual(keyIn(makeWorktree('react 20')), key);
  assert.notEqual(keyIn(worktree, 'react with a patch'), key);
  const given = { ...worktree.given, configString: '{"globals":{}}' };
  assert.notEqual(keyIn({ ...worktree, given }), key);
  writeFileSync(join(worktree.root, 'babel.config.js'), 'module.exports = { plugins: [] };');
  assert.notEqual(keyIn(worktree), key);
});

test('a file outside the repository and a run with coverage keep the key of Babel', () => {
  const { root, given, file } = makeWorktree();
  const { covers } = openCacheKeys(root);

  assert.equal(covers(file, given), true);
  assert.equal(covers(`${root}-other/node_modules/react/index.js`, given), false);
  assert.equal(covers(file, { ...given, instrument: true }), false);
});
