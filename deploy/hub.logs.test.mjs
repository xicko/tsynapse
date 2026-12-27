import assert from 'node:assert/strict';
import {
  appendFileSync,
  existsSync,
  mkdirSync,
  readdirSync,
  readFileSync,
  writeFileSync,
} from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';
import { gunzipSync, gzipSync } from 'node:zlib';

import { computerWith, refused, succeeded } from './testing/computer.mjs';

function logsOf(computer) {
  const folder = join(computer.home, 'logs');
  if (!existsSync(folder)) return [];
  const names = readdirSync(folder).sort();
  for (const name of names) assert.equal(computer.mode(join('logs', name)), '600');
  return names.map((name) =>
    gunzipSync(readFileSync(join(folder, name)))
      .toString()
      .trim(),
  );
}

function countTheTime(computer) {
  const day = '$(ls "$HOME/tsynapse/logs" | wc -l)';
  const script = `#!/bin/sh\necho 2999-01-0${day}T000000Z\n`;
  writeFileSync(join(computer.tools, 'date'), script, { mode: 0o755 });
}

test('an update keeps what the hub before it said', async (t) => {
  const computer = await computerWith(t, 'v1');
  assert.deepEqual(logsOf(computer), []);
  succeeded(await computer.install('v2'));
  assert.deepEqual(logsOf(computer), ['what v1 said']);
});

test('only the logs of the last two hubs stay', async (t) => {
  const computer = await computerWith(t, 'v1');
  mkdirSync(join(computer.home, 'logs'));
  for (const day of [1, 2, 3]) {
    const name = `hub-2001-01-0${day}T000000Z.log.gz`;
    writeFileSync(join(computer.home, 'logs', name), gzipSync(`day ${day}`), { mode: 0o600 });
  }
  succeeded(await computer.install('v2'));
  assert.deepEqual(logsOf(computer), ['day 3', 'what v1 said']);
});

test('a version that does not start leaves its log, too', async (t) => {
  const computer = await computerWith(t, 'v1');
  countTheTime(computer);
  computer.change({ broken: ['v2'] });
  refused(await computer.install('v2'), /v2 does not start/);
  succeeded(computer.hub('back'));
  assert.deepEqual(logsOf(computer), ['what v1 said', 'what v2 said']);
});

test('a start keeps a log only when it makes a new hub', async (t) => {
  const computer = await computerWith(t, 'v1');
  succeeded(computer.hub('start'));
  assert.deepEqual(logsOf(computer), []);
  appendFileSync(join(computer.home, 'hub.env'), 'TSYN_TRUST_FROM=none\n');
  succeeded(computer.hub('start'));
  assert.deepEqual(logsOf(computer), ['what v1 said']);
});

test('a hub starts although its log cannot be kept', async (t) => {
  const computer = await computerWith(t, 'v1');
  writeFileSync(join(computer.home, 'logs'), 'a file in the way');
  succeeded(await computer.install('v2'));
  assert.equal(computer.docker.running, 'v2');
  assert.equal(computer.read('logs'), 'a file in the way');
});
