import assert from 'node:assert/strict';
import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { computerWith, refused, succeeded } from './testing/computer.mjs';

const secrets = {
  TSYN_IMPORT_MONGO_URI: 'mongodb://reader:private@127.0.0.1/tsync',
  TSYN_IMPORT_SUPABASE_SECRET_KEY: 'private-key',
};

async function prepare(t) {
  const computer = await computerWith(t, 'v1');
  const storage = join(computer.folder, 'tsync storage');
  mkdirSync(storage);
  const bring = (options, environment = secrets) =>
    computer.run(join(computer.home, 'hub.sh'), ['import-tsync', ...options], environment);
  return { computer, storage, bring };
}

test('looking at tsync changes nothing', async (t) => {
  const { computer, storage, bring } = await prepare(t);
  const before = computer.docker;
  succeeded(bring(['--storage', storage, '--time-zone', 'Europe/London']));
  assert.deepEqual(computer.docker, before);
  assert.deepEqual(computer.backups(), []);
  const call = computer.calls().at(-1);
  assert.ok(call.includes(`--volume ${storage}:${storage}:ro `), call);
  assert.ok(
    call.endsWith(` once import-tsync --storage ${storage} --time-zone Europe/London`),
    call,
  );
});

test('an import saves the data first and leaves the hub running', async (t) => {
  const { computer, storage, bring } = await prepare(t);
  computer.write('a note');
  const told = succeeded(bring(['--storage', storage, '--apply']));
  const [backup] = computer.kept();
  assert.match(backup, /-before-import\.tar$/);
  assert.ok(told.includes(backup), told);
  assert.deepEqual(computer.savedNotes(backup), ['a note']);
  assert.deepEqual(computer.docker.data.notes, ['a note', 'from tsync']);
  assert.equal(computer.docker.running, 'v1');
});

test('nothing is imported when the data cannot be saved', async (t) => {
  const { computer, storage, bring } = await prepare(t);
  computer.change({ failBackup: true });
  refused(bring(['--storage', storage, '--apply']), /nothing was imported/);
  assert.deepEqual(computer.docker.data.notes, []);
});

test('the secrets of tsync are in no command', async (t) => {
  const { computer, storage, bring } = await prepare(t);
  succeeded(bring(['--storage', storage]));
  const calls = computer.calls().join('\n');
  for (const name of Object.keys(secrets)) assert.ok(calls.includes(`--env ${name} `), calls);
  assert.ok(!calls.includes('private'), calls);
});

test('an import without an address or a storage folder does not start', async (t) => {
  const { computer, storage, bring } = await prepare(t);
  const before = computer.calls();
  refused(bring(['--storage', storage], {}), /set TSYN_IMPORT_MONGO_URI/);
  refused(bring(['--storage', join(storage, 'missing')]), /there is no folder/);
  assert.deepEqual(computer.calls(), before);
});
