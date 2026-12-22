import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { test } from 'node:test';

import { followGroups } from './groups.mjs';
import { allEnd, eventually } from './testing/project.mjs';

test('a process in a group of its own is ended after the one that started it is gone', async (t) => {
  const source = `
    const { spawn } = require('node:child_process');
    const child = spawn('sleep', ['60'], { detached: true, stdio: 'ignore' });
    console.log(child.pid);`;
  const parent = spawn(process.execPath, ['--eval', source], {
    detached: true,
    stdio: ['ignore', 'pipe', 'inherit'],
  });
  t.after(() => parent.kill('SIGKILL'));
  const followed = followGroups(parent.pid);
  const child = Number(await once(parent.stdout, 'data'));
  await eventually('the group of the child is known', () => followed.groups.has(child));
  parent.kill('SIGKILL');
  await once(parent, 'exit');
  await followed.end();
  await allEnd([child]);
  assert.equal(followed.groups.size, 0);
});
