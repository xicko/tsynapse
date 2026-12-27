import assert from 'node:assert/strict';
import { test } from 'node:test';
import { setTimeout as wait } from 'node:timers/promises';

import { plan } from './plan.mjs';
import { capacityOf, gentleCapacity, runStage } from './schedule.mjs';

test('the weaker of processors and memory limits how much runs at once', () => {
  const gibibyte = 1024 ** 3;
  assert.equal(capacityOf(10, 16 * gibibyte), 10);
  assert.equal(capacityOf(10, 8 * gibibyte), 5);
  assert.equal(capacityOf(4, 64 * gibibyte), 4);
  assert.equal(capacityOf(1, gibibyte), 1);
});

test('a gentle run leaves half of the computer free and still runs', () => {
  assert.equal(gentleCapacity(10), 5);
  assert.equal(gentleCapacity(5), 2);
  assert.equal(gentleCapacity(1), 1);
});

test('checks run side by side and never above the capacity', async () => {
  const checks = [3, 9, 2, 2, 1, 4, undefined, 3].map((cost, name) => ({ name, cost }));
  const done = [];
  let used = 0;
  let most = 0;
  await runStage(checks, {
    capacity: 5,
    start: async ({ name, cost = 1 }) => {
      const taken = Math.min(cost, 5);
      used += taken;
      most = Math.max(most, used);
      await wait(10 * (name % 3));
      used -= taken;
      done.push(name);
    },
  });
  assert.equal(most, 5);
  assert.deepEqual(done.sort(), [0, 1, 2, 3, 4, 5, 6, 7]);
});

test('an error of the script itself is not swallowed', async () => {
  const start = () => Promise.reject(new Error('broken script'));
  await assert.rejects(runStage([{ name: 'any' }], { capacity: 1, start }), /broken script/);
});

test('a generator never runs beside a check that reads its files', () => {
  const stages = plan({ base: 'origin/main', platform: 'darwin' });
  const names = stages.map((stage) => stage.map(({ name }) => name));
  assert.deepEqual(names[0], ['install']);
  assert.deepEqual(names.slice(-2), [['server-generated'], ['client-generated']]);
  const all = names.flat();
  assert.equal(new Set(all).size, all.length);
});

test('what measures time or drives a browser runs beside nothing', () => {
  const stages = plan({ base: 'origin/main', platform: 'darwin' });
  const alone = [
    'scripts',
    'server-test',
    'server-monterey',
    'scrolling',
    'accessibility',
    'states',
  ];
  for (const name of alone) {
    const [stage] = stages.filter((checks) => checks.some((check) => check.name === name));
    assert.deepEqual([stage.length, stage[0].again], [1, true], name);
  }
});

test('the search for secrets reads the history of HEAD, not of every branch', () => {
  const checks = plan({ base: 'origin/main', platform: 'darwin' }).flat();
  const { commands } = checks.find(({ name }) => name === 'secrets');
  assert.match(commands[0], / --log-opts=HEAD /);
});
