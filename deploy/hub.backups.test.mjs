import assert from 'node:assert/strict';
import { appendFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { computerWith, refused, succeeded } from './testing/computer.mjs';

function dayOf(number) {
  return `tsynapse-2001-01-${String(number).padStart(2, '0')}T040000Z.tar`;
}

function addBackups(computer, count) {
  for (let day = 1; day <= count; day += 1) computer.addBackup(dayOf(day));
}

test('the last 7 backups stay, and the one from before the update', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.change({ older: ['v1'] });
  computer.addBackup('photos.tar');
  succeeded(await computer.install('v2'));
  const needed = computer.setting('TSYNAPSE_PREVIOUS_BACKUP');
  for (let day = 1; day <= 9; day += 1) computer.addBackup(`tsynapse-2999-01-0${day}T000000Z.tar`);
  addBackups(computer, 3);
  succeeded(computer.hub('backup'));
  const left = computer.backups();
  assert.ok(left.includes(needed) && left.includes('photos.tar'), left.join());
  assert.equal(left.filter((name) => name.startsWith('tsynapse-2999')).length, 7);
  assert.equal(left.filter((name) => name.startsWith('tsynapse-2001')).length, 0);
});

test('a new backup stays, although the clock was wrong when the others were made', async (t) => {
  const computer = await computerWith(t, 'v1');
  for (let day = 1; day <= 9; day += 1) computer.addBackup(`tsynapse-2999-01-0${day}T000000Z.tar`);
  const saved = /tsynapse-[^/]*\.tar$/m.exec(succeeded(computer.hub('backup')))?.[0];
  assert.ok(computer.backups().includes(saved), `${saved} is gone`);
});

test('the number of backups to keep is chosen once and used by every command', async (t) => {
  const computer = await computerWith(t, 'v1');
  succeeded(computer.hub('keep', '20'));
  addBackups(computer, 25);
  assert.equal(computer.backups().length, 25);
  succeeded(computer.hub('backup'));
  assert.equal(computer.backups().length, 20);
  succeeded(await computer.install('v2'));
  assert.equal(computer.backups().length, 20);
  succeeded(computer.hub('restore', join(computer.home, 'backups', computer.backups()[0])));
  assert.equal(computer.backups().length, 20);
  assert.equal(computer.mode('.env'), '600');
});

test('a hub that does not start with restored data names the way back', async (t) => {
  const computer = await computerWith(t, 'v1');
  computer.write('from the backup');
  succeeded(computer.hub('backup'));
  const backup = join(computer.home, 'backups', computer.backups()[0]);
  computer.write('from today');
  computer.change({ broken: ['v1'] });
  const told = refused(computer.hub('restore', backup), /does not start with the restored data/);
  assert.deepEqual(computer.docker.data.notes, ['from the backup']);
  const [saved] = computer.kept();
  assert.ok(told.includes(`hub.sh restore ${saved} --without-backup`), told);
  const careless = computer.hub('restore', backup, '--without-backup');
  assert.ok(!refused(careless, /does not start/).includes('go back to the data'));
  computer.change({ broken: [] });
  succeeded(computer.hub('restore', saved, '--without-backup'));
  assert.deepEqual(computer.docker.data.notes, ['from the backup', 'from today']);
  assert.equal(computer.docker.running, 'v1');
});

test('nonsense instead of a number deletes no backup', async (t) => {
  const computer = await computerWith(t, 'v1');
  addBackups(computer, 9);
  for (const nonsense of [[], [''], ['0'], ['-1'], ['30d'], ['all'], ['99999999999999999999']]) {
    refused(computer.hub('keep', ...nonsense), /from 1 to 9999/);
  }
  assert.equal(computer.setting('TSYNAPSE_KEEP_BACKUPS'), undefined);

  appendFileSync(join(computer.home, '.env'), 'TSYNAPSE_KEEP_BACKUPS=30d\n');
  assert.match(succeeded(computer.hub('backup')), /no old backup was deleted/);
  assert.equal(computer.backups().length, 10);
});

test('the rest of a backup that was cut off by a power cut is deleted', async (t) => {
  const computer = await computerWith(t, 'v1');
  writeFileSync(join(computer.home, 'backups', `${dayOf(1)}.part`), 'private');
  succeeded(computer.hub('backup'));
  const [saved, ...others] = computer.backups();
  assert.match(saved, /\.tar$/);
  assert.deepEqual(others, []);
});

test('a full disk costs the oldest files, but never the last two', async (t) => {
  const computer = await computerWith(t, 'v1');
  addBackups(computer, 5);
  computer.change({ free: 512 + 500, size: 300 * 1024 ** 2 });
  succeeded(computer.hub('backup'));
  assert.deepEqual(computer.backups().slice(0, -1), [dayOf(4), dayOf(5)]);

  computer.change({ free: 512 + 400 });
  const told = refused(
    computer.hub('backup'),
    /the disk is too full for a backup, 101 MB are missing/,
  );
  assert.match(told, /the backup failed/);
  assert.equal(computer.backups().length, 2);
});

test('the owner is told that the line in the crontab is not needed any more', async (t) => {
  const computer = await computerWith(t, 'v1');
  writeFileSync(join(computer.folder, 'crontab'), '0 4 * * * $HOME/tsynapse/hub.sh backup\n');
  assert.match(succeeded(await computer.install('v2')), /every night by itself now/);
});
