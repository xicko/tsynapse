import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, renameSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { withoutRepository } from '../verify/tools.mjs';
import { changedMigrations, migrations } from './migrations.mjs';

function released(t) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-migrations-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  const git = (...options) => {
    const { status, stderr } = spawnSync('git', options, {
      cwd: folder,
      encoding: 'utf8',
      env: { ...withoutRepository(process.env), GIT_CONFIG_GLOBAL: '/dev/null' },
    });
    assert.equal(status, 0, stderr);
  };
  const at = (name) => join(folder, migrations, name);
  mkdirSync(at('.'), { recursive: true });
  for (const name of ['1_notes.sql', '2_files.sql', '3_nodes.sql']) {
    writeFileSync(at(name), `CREATE TABLE of_${name.slice(0, 1)} (id uuid);\n`);
  }
  git('init', '--quiet');
  git('add', '.');
  git(...['-c', 'user.name=me', '-c', 'user.email=me@example.com'], 'commit', '-qm', 'before');
  git('tag', 'v1');
  return { at, changed: () => changedMigrations(folder, 'v1') };
}

test('a new migration changes nothing that was released', (t) => {
  const { at, changed } = released(t);
  writeFileSync(at('4_push.sql'), 'CREATE TABLE push (id uuid);\n');
  assert.deepEqual(changed(), []);
});

test('a released migration that is changed, renamed or gone is named', (t) => {
  const { at, changed } = released(t);
  writeFileSync(at('1_notes.sql'), 'CREATE TABLE of_1 (id uuid, title text);\n');
  renameSync(at('2_files.sql'), at('5_files.sql'));
  rmSync(at('3_nodes.sql'));
  assert.deepEqual(
    changed(),
    ['1_notes.sql', '2_files.sql', '3_nodes.sql'].map((name) => `${migrations}/${name}`),
  );
});
