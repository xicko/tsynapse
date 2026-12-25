import assert from 'node:assert/strict';
import { createServer } from 'node:net';
import { test } from 'node:test';
import { setTimeout as wait } from 'node:timers/promises';

import { eventually, freePorts } from './testing/project.mjs';
import { placesOf, takeAllTurns, takeTurn } from './turn.mjs';

let lastRun = 0;

function start(take, ports, folder, began) {
  const run = { waitsFor: [] };
  const holder = { folder, pid: (lastRun += 1) };
  const onWait = (other) => run.waitsFor.push(other.folder);
  run.turn = take({ ports, holder, onWait, began });
  run.turn.then((leave) => (run.leave = leave));
  return run;
}

const works = (run) => eventually('the run has its turn', () => run.leave);
const waits = (run) => eventually('the run waits', () => run.waitsFor.length > 0);

test('a run gets its turn when the connection to the one before breaks', async () => {
  const ports = await freePorts(1);
  const visitors = [];
  const before = createServer((visitor) => {
    visitors.push(visitor);
    visitor.write(`tsynapse verify ${JSON.stringify({ folder: 'before', pid: 7 })}\n`);
  }).listen(ports[0], '127.0.0.1');
  const run = start(takeTurn, ports, 'after');
  await waits(run);
  before.close();
  visitors.forEach((visitor) => visitor.resetAndDestroy());
  await works(run);
  run.leave();
  assert.deepEqual(run.waitsFor, ['before']);
});

test('two folders have a turn at the same time and a third one waits', async () => {
  const ports = await freePorts(2);
  const [first, second] = ['first', 'second'].map((folder) => start(takeTurn, ports, folder));
  await Promise.all([works(first), works(second)]);
  const third = start(takeTurn, ports, 'third');
  await waits(third);
  assert.equal(third.leave, undefined);
  second.leave();
  await works(third);
  first.leave();
  third.leave();
});

test('runs in the same folder take turns although a place is free', async () => {
  const ports = await freePorts(2);
  let busy = 0;
  let most = 0;
  const work = async () => {
    const leave = await start(takeTurn, ports, 'same').turn;
    most = Math.max(most, (busy += 1));
    await wait(50);
    busy -= 1;
    leave();
  };
  await Promise.all([work(), work(), work()]);
  assert.equal(most, 1);
});

test('a full check waits for all others and nobody passes it', async () => {
  const ports = await freePorts(2);
  const first = start(takeTurn, ports, 'first');
  await works(first);
  const second = start(takeTurn, ports, 'second');
  await works(second);
  first.leave();
  const full = start(takeAllTurns, ports, 'full');
  await eventually('the full check waits', () => full.waitsFor.includes('second'));
  const later = start(takeTurn, ports, 'later');
  await eventually('the later run waits', () => later.waitsFor.includes('full'));
  second.leave();
  await works(full);
  await wait(200);
  assert.equal(later.leave, undefined);
  full.leave();
  await works(later);
  later.leave();
});

test('who waits longest is next', async () => {
  const ports = await freePorts(1);
  const first = start(takeTurn, ports, 'first');
  await works(first);
  const minutesAgo = (minutes) => Date.now() - minutes * 60_000;
  const later = start(takeTurn, ports, 'later', minutesAgo(1));
  const longest = start(takeTurn, ports, 'longest', minutesAgo(20));
  await Promise.all([waits(later), waits(longest)]);
  first.leave();
  await works(longest);
  assert.equal(later.leave, undefined);
  longest.leave();
  await works(later);
  later.leave();
});

test('a small computer has one place', () => {
  assert.equal(placesOf(5).length, 1);
  assert.equal(placesOf(14).length, 2);
});
