import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, renameSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { withoutRepository } from '../verify/tools.mjs';
import { changedMigrations, migrations } from './migrations.mjs';

const nameOf = (number, about) => `2026010100000${number}_${about}.sql`;
const [notes, files, nodes] = ['notes', 'files', 'nodes'].map((about, index) =>
  nameOf(index + 1, about),
);

function released(t, names = [notes, files, nodes]) {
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
  for (const name of names) writeFileSync(at(name), 'CREATE TABLE one (id uuid);\n');
  git('init', '--quiet');
  git('add', '.');
  git(...['-c', 'user.name=me', '-c', 'user.email=me@example.com'], 'commit', '-qm', 'before');
  git('tag', 'v1');
  return { at, changed: () => changedMigrations(folder, 'v1') };
}

test('a new migration changes nothing that was released', (t) => {
  const { at, changed } = released(t);
  writeFileSync(at(nameOf(4, 'push')), 'CREATE TABLE push (id uuid);\n');
  assert.deepEqual(changed(), []);
});

test('a released migration that is changed, renamed or gone is named', (t) => {
  const { at, changed } = released(t);
  writeFileSync(at(notes), 'CREATE TABLE one (id uuid, title text);\n');
  renameSync(at(files), at(nameOf(5, 'files')));
  rmSync(at(nodes));
  assert.deepEqual(
    changed(),
    [notes, files, nodes].map((name) => `${migrations}/${name}`),
  );
});

test('a release from before the migrations were counted is not compared', (t) => {
  const { changed } = released(t, ['20260101101112_notes.sql']);
  assert.equal(changed(), undefined);
});
