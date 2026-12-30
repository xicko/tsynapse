import assert from 'node:assert/strict';
import {
  existsSync,
  mkdirSync,
  readdirSync,
  readFileSync,
  renameSync,
  symlinkSync,
  writeFileSync,
} from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { writeChecksums } from './release/contents.mjs';
import { Computer, computerWith, login, refused, succeeded } from './testing/computer.mjs';

test('one command installs a hub that belongs to one login', async (t) => {
  const computer = new Computer(t);
  const output = succeeded(await computer.install('v1', login));
  assert.equal(computer.docker.running, 'v1');
  assert.equal(computer.read('hub.env'), `TSYN_ALLOWED_LOGINS=${login}\n`);
  assert.match(computer.setting('TSYNAPSE_DATABASE_PASSWORD'), /^[0-9a-f]{64}$/);
  assert.equal(computer.mode('.env'), '600');
  assert.equal(computer.mode('hub.env'), '600');
  assert.equal(computer.mode('.'), '700');
  assert.deepEqual(computer.backups(), []);
  assert.match(output, /^ {2}http:\/\/100\.64\.0\.1:7420$/m);
});

test('a link to the script manages the hub as well', async (t) => {
  const computer = await computerWith(t, 'v1');
  const link = join(computer.tools, 'hub');
  symlinkSync(join(computer.home, 'hub.sh'), link);
  succeeded(computer.run(link, ['backup']));
  assert.equal(computer.backups().length, 1);
});

test('two hubs do not share a password', async (t) => {
  const [one, other] = [await computerWith(t, 'v1'), await computerWith(t, 'v1')];
  const name = 'TSYNAPSE_DATABASE_PASSWORD';
  assert.notEqual(one.setting(name), other.setting(name));
});

test('an install without a usable login leaves nothing behind', async (t) => {
  for (const wrong of [['me@example.com\nTSYN_ENV=development'], ['a b']]) {
    const computer = new Computer(t);
    refused(await computer.install('v1', ...wrong), /name the login/);
    assert.equal(existsSync(computer.home), false);
    assert.deepEqual(computer.docker.images, []);
  }
});

test('the hub does not move into the folder of the source code', async (t) => {
  const computer = new Computer(t);
  const source = join(computer.home, '.git');
  mkdirSync(source, { recursive: true });
  const script = join(await computer.release('v1'), 'hub.sh');
  refused(computer.run(script, ['install', login]), /mv .*tsynapse .*tsynapse-source/);
  assert.deepEqual(readdirSync(computer.home), ['.git']);
  assert.deepEqual(computer.docker.images, []);

  renameSync(computer.home, `${computer.home}-source`);
  succeeded(computer.run(script, ['install', login]));
  mkdirSync(source);
  succeeded(await computer.install('v2'));
  assert.equal(computer.docker.running, 'v2');
});

test('without a login the hub belongs to the owner of the computer', async (t) => {
  const computer = new Computer(t);
  const output = succeeded(await computer.install('v1'));
  assert.equal(computer.read('hub.env'), `TSYN_ALLOWED_LOGINS=${login}\n`);
  assert.match(output, new RegExp(`the hub belongs to ${login}`));
});

test('a tagged computer has no owner, so a login must be named', async (t) => {
  const computer = new Computer(t);
  const folder = await computer.release('v1');
  const install = (...logins) =>
    computer.run(join(folder, 'hub.sh'), ['install', ...logins], { FAKE_OWNER: 'tagged-devices' });
  refused(install(), /name the login/);
  assert.equal(existsSync(computer.home), false);
  succeeded(install('other@example.com'));
  assert.equal(computer.read('hub.env'), 'TSYN_ALLOWED_LOGINS=other@example.com\n');
});

test('a damaged release is not installed', async (t) => {
  const computer = new Computer(t);
  const folder = await computer.release('v1');
  writeFileSync(join(folder, 'web', 'index.html'), 'changed');
  refused(computer.run(join(folder, 'hub.sh'), ['install', login]), /damaged/);
  assert.equal(existsSync(computer.home), false);
});

test('a computer that cannot run a hub is told why', async (t) => {
  const cases = [
    [{}, { FAKE_SYSTEM: 'Darwin' }, /needs a Linux computer/],
    [{}, { FAKE_OFFLINE: 'yes' }, /Tailscale is not connected/],
    [{}, { FAKE_STOPPED: 'yes' }, /Tailscale is not connected/],
    [{ security: '[name=seccomp name=rootless]' }, {}, /rootless/],
    [{ forbidden: true }, {}, /may not use Docker yet.+usermod -aG docker/],
    [{ stopped: true }, {}, /Docker does not run.+systemctl enable --now docker/],
    [{ withoutCompose: true }, {}, /needs Docker Compose/],
    [{ engine: '24.0.9' }, {}, /Docker 25 or newer is needed, this is 24\.0\.9/],
  ];
  for (const [state, environment, reason] of cases) {
    const computer = new Computer(t);
    computer.change(state);
    const folder = await computer.release('v1');
    refused(computer.run(join(folder, 'hub.sh'), ['install', login], environment), reason);
    assert.equal(existsSync(computer.home), false);
  }
});

test('a computer that does not start Docker by itself still gets a hub', async (t) => {
  const computer = new Computer(t);
  const folder = await computer.release('v1');
  const disabled = { FAKE_DISABLED: 'yes' };
  const output = succeeded(computer.run(join(folder, 'hub.sh'), ['install', login], disabled));
  assert.match(output, /sudo systemctl enable docker/);
  assert.equal(computer.docker.running, 'v1');
});

test('installing the same version again changes nothing', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.write('a note');
  const before = [computer.read('.env'), computer.read('hub.env')];
  const folder = join(computer.folder, 'tsynapse-v1');
  succeeded(computer.run(join(folder, 'hub.sh'), ['install']));
  assert.deepEqual([computer.read('.env'), computer.read('hub.env')], before);
  assert.deepEqual(computer.docker.data.notes, ['a note']);
  assert.deepEqual(computer.backups(), []);
});

test('an update saves the data first and keeps the settings', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.write('a note');
  const password = computer.setting('TSYNAPSE_DATABASE_PASSWORD');
  writeFileSync(join(computer.home, 'hub.env'), `TSYN_ALLOWED_LOGINS=${login}\nTSYN_X=1\n`);
  succeeded(await computer.install('v2'));
  assert.equal(computer.docker.running, 'v2');
  assert.equal(computer.setting('TSYNAPSE_DATABASE_PASSWORD'), password);
  assert.match(computer.read('hub.env'), /TSYN_X=1/);
  const [backup] = computer.kept();
  assert.equal(computer.setting('TSYNAPSE_PREVIOUS_BACKUP'), backup);
  assert.deepEqual(computer.backups(), []);
  const update = computer
    .calls()
    .slice(computer.calls().findLastIndex((call) => /^import /.test(call)));
  const stopped = update.findIndex((call) => call.endsWith(' stop hub'));
  const saved = update.findIndex((call) => call.endsWith(' once backup --keep before-update'));
  assert.ok(stopped >= 0 && stopped < saved, 'the backup misses the last changes');
  assert.deepEqual(computer.savedNotes(backup), ['a note']);
});

test('an update from a version that keeps no backups writes one file, and going back finds it', async (t) => {
  const computer = new Computer(t);
  computer.change({ older: ['v1'], schemas: { v2: 2 } });
  succeeded(await computer.install('v1', login));
  computer.write('a note');
  succeeded(await computer.install('v2'));
  const [backup] = computer.backups();
  assert.match(backup, /-before-update\.tar$/);
  assert.equal(computer.setting('TSYNAPSE_PREVIOUS_BACKUP'), backup);
  assert.equal(computer.mode(join('backups', backup)), '600');
  computer.write('new');
  succeeded(computer.hub('back', '--restore'));
  assert.equal(computer.docker.running, 'v1');
  assert.deepEqual(computer.docker.data.notes, ['a note']);
});

test('only the version before the present one is kept', async (t) => {
  const computer = await computerWith(t, 'v1', 'v2', 'v3');
  assert.deepEqual(computer.docker.images.sort(), ['v2', 'v3']);
  assert.deepEqual(readdirSync(join(computer.home, 'releases')).sort(), ['v2', 'v3']);
});

test('an update that does not fit leaves the old version running', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.change({ unfit: ['v2'] });
  refused(await computer.install('v2'), /v1 runs again/);
  assert.equal(computer.docker.running, 'v1');
  assert.equal(computer.setting('TSYNAPSE_VERSION'), 'v1');
  assert.equal(computer.setting('TSYNAPSE_PREVIOUS_VERSION'), undefined);
  succeeded(computer.hub('start'));
});

test('an update that stops halfway through the database leaves the old version and its data', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.write('a note');
  computer.change({ schemas: { v2: 2 }, halfFit: ['v2'] });
  refused(await computer.install('v2'), /v1 runs again/);
  assert.equal(computer.docker.running, 'v1');
  assert.deepEqual(computer.docker.data, { notes: ['a note'], schema: 1 });
  assert.equal(computer.setting('TSYNAPSE_VERSION'), 'v1');
  succeeded(computer.hub('backup'));
});

test('an older release does not replace a newer one that changed the database', async (t) => {
  const computer = new Computer(t);
  computer.change({ schemas: { v2: 2 } });
  succeeded(await computer.install('v2', login));
  refused(await computer.install('v1'), /v2 runs again/);
  assert.equal(computer.docker.running, 'v2');
});

function usePostgres(folder, version) {
  const file = join(folder, 'compose.yml');
  writeFileSync(file, readFileSync(file, 'utf8').replace(/postgres:\d+/, `postgres:${version}`));
}

test('another version of Postgres does not start with an empty database', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.write('a note');
  const folder = await computer.release('v2');
  usePostgres(folder, 99);
  await writeChecksums(folder);
  const before = computer.calls().length;
  refused(computer.run(join(folder, 'hub.sh'), ['install']), /Postgres 99, .* nothing was changed/);
  assert.equal(computer.docker.running, 'v1');
  assert.equal(computer.setting('TSYNAPSE_VERSION'), 'v1');
  assert.deepEqual(computer.docker.data.notes, ['a note']);
  assert.ok(
    !computer
      .calls()
      .slice(before)
      .some((call) => / (stop|up|import) /.test(call)),
  );
});

test('going back to another version of Postgres is refused', async (t) => {
  const computer = await computerWith(t, 'v1', 'v2');
  usePostgres(join(computer.home, 'releases', 'v1'), 17);
  refused(computer.hub('back'), /v1 uses Postgres 17, .* nothing was changed/);
  refused(computer.hub('back', '--restore'), /nothing was changed/);
  assert.equal(computer.docker.running, 'v2');
});

test('nothing is updated when the data cannot be saved', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.change({ failBackup: true });
  refused(await computer.install('v2'), /nothing was changed/);
  assert.equal(computer.docker.running, 'v1');
  assert.equal(computer.setting('TSYNAPSE_VERSION'), 'v1');
  assert.deepEqual(computer.backups(), []);
});

test('going back keeps the data when both versions understand it', async (t) => {
  const computer = await computerWith(t, 'v1', 'v2');
  computer.write('written by v2');
  succeeded(computer.hub('back'));
  assert.equal(computer.docker.running, 'v1');
  assert.deepEqual(computer.docker.data.notes, ['written by v2']);
  refused(computer.hub('back'), /no version to go back to/);
  assert.equal(computer.docker.running, 'v1');
});

test('going back past a change of the database needs the old data', async (t) => {
  const computer = new Computer(t);
  computer.change({ schemas: { v2: 2 } });
  succeeded(await computer.install('v1', login));
  computer.write('old');
  succeeded(await computer.install('v2'));
  computer.write('new');
  refused(computer.hub('back'), /back --restore/);
  assert.equal(computer.docker.running, 'v2');
  assert.deepEqual(computer.docker.data.notes, ['old', 'new']);

  succeeded(computer.hub('back', '--restore'));
  assert.equal(computer.docker.running, 'v1');
  assert.deepEqual(computer.docker.data.notes, ['old']);
  const saved = computer.kept().find((name) => name.includes('before-back'));
  assert.deepEqual(computer.savedNotes(saved), ['old', 'new']);
});

test('a version that does not start can be left again', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.change({ broken: ['v2'] });
  refused(await computer.install('v2'), /hub\.sh back/);
  succeeded(computer.hub('back'));
  assert.equal(computer.docker.running, 'v1');
});

test('a backup that fails removes no older one', async (t) => {
  const computer = await computerWith(t, 'v1');
  succeeded(computer.hub('backup'));
  const before = computer.backups();
  computer.change({ failBackup: true });
  refused(computer.hub('backup'), /the backup failed/);
  assert.deepEqual(computer.backups(), before);
});

test('a restore replaces the data and saves what was there', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.write('first');
  succeeded(computer.hub('backup'));
  const [backup] = computer.backups();
  computer.write('second');
  succeeded(computer.hub('restore', join(computer.home, 'backups', backup)));
  assert.equal(computer.docker.running, 'v1');
  assert.deepEqual(computer.docker.data.notes, ['first']);
  const [saved] = computer.kept();
  assert.deepEqual(computer.savedNotes(saved), ['first', 'second']);
});

test('a restore that fails leaves the hub as it was', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.write('a note');
  refused(
    computer.hub('restore', join(computer.folder, 'missing.tar')),
    /there is no backup [^\n]+\. Name a file or a backup from this list/,
  );
  const broken = join(computer.folder, 'broken.tar');
  writeFileSync(broken, 'not a backup');
  refused(computer.hub('restore', broken), /not restored/);
  assert.equal(computer.docker.running, 'v1');
  computer.change({ failBackup: true });
  refused(computer.hub('restore', broken), /--without-backup/);
  assert.equal(computer.docker.running, 'v1');
  assert.deepEqual(computer.docker.data.notes, ['a note']);
});

test('a backup that the hub keeps is restored by its name', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.write('first');
  succeeded(await computer.install('v2'));
  const [backup] = computer.kept();
  computer.write('second');
  assert.ok(succeeded(computer.hub('backups')).includes(backup));
  succeeded(computer.hub('restore', backup));
  assert.equal(computer.docker.running, 'v2');
  assert.deepEqual(computer.docker.data.notes, ['first']);
  refused(computer.hub('restore', 'tsynapse-2001-01-01T040000Z.tar'), /hub\.sh backups/);
  refused(computer.hub('restore', '--without-backup'), /hub\.sh backups/);
  assert.equal(computer.docker.running, 'v2');
});

test('damaged files are left out only when that is asked for', async (t) => {
  const computer = await computerWith(t, 'v1');
  const file = join(computer.folder, 'damaged.tar');
  writeFileSync(file, JSON.stringify({ notes: ['old'], schema: 1, damaged: true }));
  refused(computer.hub('restore', file), /not restored/);
  assert.deepEqual(computer.docker.data.notes, []);
  succeeded(computer.hub('restore', file, '--without-missing'));
  assert.deepEqual(computer.docker.data.notes, ['old']);
});

test('data that cannot be saved is replaced only when that is asked for', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.write('good');
  succeeded(computer.hub('backup'));
  const backup = join(computer.home, 'backups', computer.backups()[0]);
  computer.write('from a newer version');
  computer.change({ data: { ...computer.docker.data, schema: 2 } });
  const told = refused(computer.hub('restore', backup), /nothing was changed/);
  assert.ok(told.includes(`restore ${backup} --without-backup`), told);
  assert.equal(computer.docker.data.schema, 2);
  succeeded(computer.hub('restore', backup, '--without-backup'));
  assert.equal(computer.docker.running, 'v1');
  assert.deepEqual(computer.docker.data, { notes: ['good'], schema: 1 });
});

test('trust is added to what was trusted, and nonsense is refused', async (t) => {
  const computer = await computerWith(t, 'v1');
  succeeded(computer.hub('trust', 'adb:nONE1CNTRL'));
  succeeded(computer.hub('trust', 'terminal:nTWO2CNTRL'));
  const trusted = /^TSYN_TRUSTED_NODES=adb:nONE1CNTRL,terminal:nTWO2CNTRL$/m;
  assert.match(computer.read('hub.env'), trusted);
  refused(computer.hub('trust', 'nonsense'), /nothing was changed/);
  assert.match(computer.read('hub.env'), trusted);
  assert.equal(computer.mode('hub.env'), '600');
  assert.equal(existsSync(join(computer.home, 'hub.env.before')), false);
});

test('the hub can read a credentials file that nobody else can', async (t) => {
  const computer = await computerWith(t, 'v1');
  const file = join('credentials', 'fcm.json');
  writeFileSync(join(computer.home, file), '{}', { mode: 0o600 });
  succeeded(computer.hub('start'));
  assert.deepEqual([computer.mode('.'), computer.mode('credentials')], ['700', '755']);
  assert.equal(computer.mode(file), '644');
});

test('removing the hub keeps its data until that is asked for', async (t) => {
  const computer = await computerWith(t, 'v1', 'v2');
  computer.write('a note');
  assert.match(succeeded(computer.hub('remove')), /hub\.sh start brings the hub back/);
  assert.equal(computer.docker.running, null);
  assert.deepEqual(computer.docker.data.notes, ['a note']);
  succeeded(computer.hub('start'));
  assert.equal(computer.docker.running, 'v2');

  writeFileSync(join(computer.home, 'mine.txt'), '');
  for (const name of [[], ['another-computer']]) {
    refused(
      computer.hub('remove', '--with-data', ...name),
      /nothing was deleted.*--with-data Linux/,
    );
    assert.deepEqual([computer.docker.running, computer.docker.data.notes], ['v2', ['a note']]);
  }
  succeeded(computer.hub('remove', '--with-data', 'Linux'));
  assert.deepEqual(readdirSync(computer.home), ['mine.txt']);
  assert.equal(computer.docker.data, null);
  assert.deepEqual(computer.docker.images, []);
});

test('a hub that is not installed is not managed', (t) => {
  const computer = new Computer(t);
  const script = new URL('hub.sh', import.meta.url).pathname;
  for (const action of ['start', 'backup', 'keep', 'back', 'remove', 'trust']) {
    refused(computer.run(script, [action]), /there is no hub in/);
  }
  assert.match(succeeded(computer.run(script, [])), /hub\.sh install \[<login>\]/);
  assert.equal(existsSync(join(computer.folder, 'calls')), false);
});

test('the secrets of the hub are in no command', async (t) => {
  const computer = await computerWith(t, 'v1', 'v2');
  succeeded(computer.hub('backup'));
  const calls = computer.calls().join('\n');
  assert.ok(calls.includes(' once backup'));
  assert.ok(!calls.includes(computer.setting('TSYNAPSE_DATABASE_PASSWORD')));
});
