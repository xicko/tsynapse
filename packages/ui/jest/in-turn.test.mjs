import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { createServer } from 'node:net';
import { fileURLToPath } from 'node:url';
import { after, test } from 'node:test';

import { freePorts } from '../../../scripts/verify/testing/project.mjs';

const program = `
  const { inTurn } = require(${JSON.stringify(fileURLToPath(new URL('in-turn.js', import.meta.url)))});
  const [ports, stays] = JSON.parse(process.env.GIVEN);
  inTurn({ maxWorkers: 4 }, ports)().then(
    ({ maxWorkers }) => {
      console.log(maxWorkers);
      if (stays) process.stdin.resume();
    },
    ({ message }) => console.log(message),
  );
`;

const started = [];
after(() => started.forEach((child) => child.kill('SIGKILL')));

function run(ports, { agent = 'one', heavy = '', helpers = '', stays = false, words = [] } = {}) {
  const child = spawn(process.execPath, ['-e', program, '--', 'jest', ...words], {
    env: {
      ...process.env,
      AGENT_SESSION_ID: agent,
      APP_TEST_HELPERS: helpers,
      TSYN_HEAVY_TURN: heavy,
      GIVEN: JSON.stringify([ports, stays]),
    },
  });
  started.push(child);
  const waits = once(child.stderr, 'data').then(String);
  const says = once(child.stdout, 'data').then((said) => String(said).trim());
  return { child, says, waits, ended: once(child, 'exit') };
}

test('an agent gets two helpers, and its run ends by itself', async () => {
  const ports = await freePorts(1);
  const first = run(ports);
  assert.equal(await first.says, '2');
  assert.deepEqual(await first.ended, [0, null]);
  assert.equal(await run(ports, { helpers: '4' }).says, '4');
});

test('a run that cannot take its turn ends by itself, too', async () => {
  const [port] = await freePorts(1);
  const other = createServer((visitor) => visitor.end('something else\n')).listen(
    port,
    '127.0.0.1',
  );
  const refused = run([port]);
  assert.match(await refused.waits, /start without a turn: another program uses port/);
  assert.equal(await refused.says, '2');
  assert.deepEqual(await refused.ended, [0, null]);
  other.close();
});

test('a person is not limited, and an agent cannot take more', async () => {
  const ports = await freePorts(1);
  assert.equal(await run(ports, { agent: '' }).says, '4');
  for (const words of [['--maxWorkers=4'], ['-w', '3'], ['--maxWorkers=50%']]) {
    assert.match(await run(ports, { words }).says, /at most 2 helpers/);
  }
  assert.equal(await run(ports, { words: ['--maxWorkers=1'] }).says, '2');
});

test('a path that would be lost behind the names of projects is refused', async () => {
  const ports = await freePorts(1);
  const saidTo = (...words) => run(ports, { words }).says;
  assert.match(
    await saidTo('--selectProjects', 'app', 'src/features'),
    /src\/features for the name/,
  );
  assert.equal(await saidTo('src/features', '--selectProjects', 'app'), '2');
  assert.equal(await saidTo('--selectProjects', 'app', '--silent', 'src/features'), '2');
  assert.equal(await saidTo('src/features'), '2');
});

test('a run waits for the one before, also when that one is killed', async () => {
  const ports = await freePorts(1);
  const first = run(ports, { stays: true });
  await first.says;
  const second = run(ports);
  assert.match(await second.waits, /take turns/);
  first.child.kill('SIGKILL');
  assert.equal(await second.says, '2');
});

test(
  'a run that has its turn in the queue for heavy work does not wait again',
  { timeout: 20_000 },
  async () => {
    const ports = await freePorts(1);
    await run(ports, { stays: true }).says;
    assert.equal(await run(ports, { heavy: '1' }).says, '2');
  },
);
