import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { followGroups } from './groups.mjs';
import { allEnd, eventually, newFolder } from './testing/project.mjs';

const source = `
  const { spawn } = require('node:child_process');
  const child = spawn('sleep', ['600'], { detached: true, stdio: 'ignore' });
  console.log(child.pid);
  setInterval(() => {}, 1000);`;

async function startFamily(t) {
  const parent = spawn(process.execPath, ['--eval', source], {
    detached: true,
    stdio: ['ignore', 'pipe', 'inherit'],
  });
  t.after(() => parent.kill('SIGKILL'));
  return { parent, child: Number(await once(parent.stdout, 'data')) };
}

test('a process in a group of its own is ended after the one that started it is gone', async (t) => {
  const { parent, child } = await startFamily(t);
  const followed = followGroups(parent.pid);
  await eventually('the group of the child is known', () => followed.groups.has(child));
  parent.kill('SIGKILL');
  await once(parent, 'exit');
  await followed.end();
  await allEnd([child]);
  assert.equal(followed.groups.size, 0);
});

test('nothing is ended before the list of processes came', async (t) => {
  const { parent, child } = await startFamily(t);
  const folder = newFolder(t);
  const { PATH } = process.env;
  t.after(() => (process.env.PATH = PATH));
  const failsTwice = `#!/bin/sh
cd '${folder}' && { mkdir first 2>/dev/null || mkdir second 2>/dev/null; } && exit 1
PATH='${PATH}' exec ps "$@"
`;
  writeFileSync(join(folder, 'ps'), failsTwice, { mode: 0o755 });
  process.env.PATH = `${folder}:${PATH}`;
  await followGroups(parent.pid).end();
  await allEnd([parent.pid, child]);
});
