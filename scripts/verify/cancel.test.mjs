import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:net';
import { join } from 'node:path';
import { test } from 'node:test';

import { allEnd, eventually, newProject } from './testing/project.mjs';

const parentSource = `
  import { spawn } from 'node:child_process';
  spawn(process.execPath, process.argv.slice(2), { stdio: 'inherit' });`;
const install = [{ name: 'install', commands: ['true'] }];

function sleeper(project) {
  const command = project.script(
    'sleeper',
    `import { spawn } from 'node:child_process';
     import { renameSync, writeFileSync } from 'node:fs';
     const children = [false, true].map((detached) =>
       spawn('sleep', ['600'], { detached, stdio: 'ignore' }),
     );
     const list = '${project.outside}/processes';
     const processes = [process, ...children].map(({ pid }) => pid);
     writeFileSync(list + '.new', processes.join(' '));
     renameSync(list + '.new', list);`,
  );
  const list = join(project.outside, 'processes');
  return {
    check: { name: 'sleeper', commands: [command, `touch ${project.outside}/second`] },
    processes: async (run) => {
      await eventually('the check runs', () => existsSync(list) || run.hasEnded);
      assert.ok(existsSync(list), run.output);
      return readFileSync(list, 'utf8').split(' ').map(Number);
    },
  };
}

function findGuard(parent) {
  const list = execFileSync('ps', ['-axo', 'pid=,ppid=,command='], { encoding: 'utf8' });
  const guard = list
    .split('\n')
    .map((line) => line.trim().split(/\s+/))
    .find(([, owner, ...command]) => Number(owner) === parent && /guard\.mjs/.test(command));
  return Number(guard[0]);
}

for (const [name, code] of [
  ['SIGINT', 130],
  ['SIGTERM', 143],
  ['SIGHUP', 129],
]) {
  test(`${name} stops the run and everything it started`, async (t) => {
    const project = await newProject(t);
    const { check, processes } = sleeper(project);
    const later = { name: 'later', commands: [`touch ${project.outside}/later`] };
    const run = project.start([install, [check], [later]]);
    const started = await processes(run);
    run.child.kill(name);
    const ended = await run.ended;
    assert.equal(ended.code, code);
    assert.equal(ended.last, `VERIFY FAILED: stopped by ${name}; without a result: sleeper, later`);
    await allEnd(started);
    for (const file of ['second', 'later']) {
      assert.equal(existsSync(join(project.outside, file)), false, file);
    }
  });
}

test('a killed run leaves no process and the next one can start', async (t) => {
  const project = await newProject(t);
  const { check, processes } = sleeper(project);
  const killed = project.start([install, [check]]);
  const started = await processes(killed);
  killed.child.kill('SIGKILL');
  const { passes, output } = await project.verify([install]);
  assert.equal(passes, true, output);
  await allEnd(started);
});

test('a run whose parent is gone stops', async (t) => {
  const project = await newProject(t);
  const { check, processes } = sleeper(project);
  const run = project.start([install, [check]], [], project.script('parent', parentSource));
  const started = await processes(run);
  run.child.kill('SIGKILL');
  const { last } = await run.ended;
  assert.match(last, /^VERIFY FAILED: the program that started it ended/);
  await allEnd(started);
});

test('a run whose guard was killed fails', async (t) => {
  const project = await newProject(t);
  const { check, processes } = sleeper(project);
  const run = project.start([install, [check]]);
  const started = await processes(run);
  process.kill(findGuard(run.child.pid), 'SIGKILL');
  const { code, last } = await run.ended;
  assert.equal(code, 1);
  assert.match(last, /^VERIFY FAILED: the guard of this run ended/);
  await allEnd(started);
});

test('a run whose reader left stops', async (t) => {
  const project = await newProject(t);
  const { check, processes } = sleeper(project);
  const short = project.script(
    'short',
    `import { existsSync } from 'node:fs';
     while (!existsSync('${project.outside}/left')) await new Promise((next) => setTimeout(next, 20));`,
  );
  const run = project.start([install, [check, { name: 'short', commands: [short] }]]);
  const started = await processes(run);
  run.child.stdout.destroy();
  writeFileSync(join(project.outside, 'left'), '');
  assert.equal((await run.ended).code, 1);
  await allEnd(started);
});

const alone = (project, goesOn = 'true') =>
  project.script(
    'alone',
    `import { existsSync, mkdirSync, rmdirSync } from 'node:fs';
     import { setTimeout as wait } from 'node:timers/promises';
     mkdirSync('${project.outside}/busy');
     do await wait(400); while (!(${goesOn}));
     rmdirSync('${project.outside}/busy');`,
  );

test('two full checks never work at the same time', async (t) => {
  const project = await newProject(t);
  const othersWait = join(project.outside, 'others-wait');
  const commands = [alone(project, `existsSync('${othersWait}')`)];
  const runs = [1, 2, 3].map(() => project.start([install, [{ name: 'alone', commands }]]));
  const waits = ({ output }) =>
    output.includes(`waiting for the run in ${project.folder}, process `);
  await eventually('two runs wait', () => runs.filter(waits).length === 2);
  writeFileSync(othersWait, '');
  for (const { ended } of runs) {
    const { code, output } = await ended;
    assert.equal(code, 0, output);
  }
});

test('heavy builds run one at a time', async (t) => {
  const project = await newProject(t);
  const commands = [alone(project)];
  const builds = ['first', 'second'].map((name) => ({ name, commands, heavy: true }));
  const { passes, output } = await project.verify([install, builds]);
  assert.equal(passes, true, output);
});

test('a file that changes while a run waits for its turn stops it', async (t) => {
  const project = await newProject(t);
  const { check, processes } = sleeper(project);
  const first = project.start([install, [check]]);
  await processes(first);
  const second = project.start([install]);
  await eventually('the second run waits', () => second.output.includes('waiting for the run'));
  project.write('generated.txt', 'edited\n');
  first.child.kill('SIGTERM');
  const { code, last } = await second.ended;
  assert.equal(code, 1);
  assert.equal(last, 'VERIFY FAILED: clean; without a result: install');
});

test('another program on the port fails the run', async (t) => {
  const project = await newProject(t);
  const other = createServer((visitor) => visitor.end('something else\n'));
  await new Promise((resolve) => other.listen(project.ports[0], '127.0.0.1', resolve));
  t.after(() => other.close());
  const { passes, last } = await project.verify([install]);
  assert.equal(passes, false);
  assert.match(last, /^VERIFY FAILED: another program uses port \d+/);
});

test('an unknown option is refused', async (t) => {
  const project = await newProject(t);
  const { code, output } = await project.start([install], ['--skip']).ended;
  assert.equal(code, 2);
  assert.match(output, /usage: pnpm verify/);
});
