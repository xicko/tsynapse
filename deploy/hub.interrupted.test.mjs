import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { computerWith } from './testing/computer.mjs';

const shells = ['/bin/sh', '/bin/dash'].filter((shell) => existsSync(shell));
const signals = ['SIGINT', 'SIGHUP', 'SIGTERM'];

async function interrupted(computer, signal, shell, script, ...options) {
  computer.change({ slowBackup: true });
  const before = computer.backups();
  const ended = await computer.interrupt(signal, shell, script, options);
  assert.ok(ended.interrupted, ended.output);
  assert.deepEqual(computer.backups(), before);
  computer.change({ slowBackup: false });
}

for (const shell of shells) {
  for (const signal of signals) {
    test(`${signal} while ${shell} saves the data leaves the hub running`, async (t) => {
      const computer = await computerWith(t, 'v1', 'v2');
      computer.write('a note');
      const settings = computer.read('.env');
      const hub = join(computer.home, 'hub.sh');
      const newer = join(await computer.release('v3'), 'hub.sh');
      const [backup] = computer.backups();
      const file = join(computer.home, 'backups', backup);
      for (const command of [
        [newer, 'install'],
        [hub, 'restore', file],
        [hub, 'back', '--restore'],
        [hub, 'backup'],
      ]) {
        await interrupted(computer, signal, shell, ...command);
        assert.equal(computer.docker.running, 'v2', command.join(' '));
        assert.deepEqual(computer.docker.data.notes, ['a note']);
        assert.equal(computer.read('.env'), settings);
      }
    });
  }
}

test('an update whose output nobody reads any more leaves the hub running', async (t) => {
  for (const shell of shells) {
    const computer = await computerWith(t, 'v1');
    const newer = join(await computer.release('v2'), 'hub.sh');
    const { output } = computer.run(shell, ['-c', '"$0" "$1" install | head -n 1', shell, newer]);
    assert.match(output, /^tsynapse: building/);
    assert.equal(computer.docker.running, 'v1');
    assert.equal(computer.setting('TSYNAPSE_VERSION'), 'v1');
  }
});
