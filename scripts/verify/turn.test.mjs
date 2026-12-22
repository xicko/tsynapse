import assert from 'node:assert/strict';
import { createServer } from 'node:net';
import { test } from 'node:test';

import { eventually, freePort } from './testing/project.mjs';
import { takeTurn } from './turn.mjs';

const holder = { folder: '/work/first', pid: 7 };

test('a run gets its turn when the connection to the one before breaks', async () => {
  const port = await freePort();
  const visitors = [];
  const before = createServer((visitor) => {
    visitors.push(visitor);
    visitor.write(`tsynapse verify ${JSON.stringify(holder)}\n`);
  }).listen(port, '127.0.0.1');
  const seen = [];
  const turn = takeTurn({ port, holder, onWait: (news) => seen.push(news) });
  await eventually('the run waits', () => seen.length === 1);
  before.close();
  visitors.forEach((visitor) => visitor.resetAndDestroy());
  const release = await turn;
  release();
  assert.deepEqual(seen, [holder]);
});
