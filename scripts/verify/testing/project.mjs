import { execFileSync, spawn, spawnSync } from 'node:child_process';
import { once } from 'node:events';
import { mkdirSync, mkdtempSync, realpathSync, rmSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:net';
import { availableParallelism, loadavg, tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { setTimeout as wait } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';

import { verify } from '../run.mjs';
import { withoutRepository } from '../tools.mjs';

const program = fileURLToPath(new URL('program.mjs', import.meta.url));
const minute = 60_000;
const files = {
  '.gitignore': '*.log\n.verify/\n',
  '.github/workflows/tools.yml': "on:\n  pull_request:\n    paths: ['tools/**']\n",
  'generated.txt': 'current\n',
  'tools/saw.txt': 'sharp\n',
};

const patience = () => minute * Math.min(5, Math.max(1, loadavg()[0] / availableParallelism()));

export async function eventually(what, holds) {
  const deadline = Date.now() + patience();
  while (!(await holds())) {
    if (Date.now() > deadline) throw new Error(`timed out waiting: ${what}`);
    await wait(20);
  }
}

function isRunning(id) {
  const { stdout } = spawnSync('ps', ['-o', 'stat=', '-p', String(id)], { encoding: 'utf8' });
  return stdout.trim() !== '' && !stdout.trim().startsWith('Z');
}

export function allEnd(processes) {
  return eventually(`${processes} end`, () => !processes.some(isRunning));
}

export async function freePorts(count) {
  const servers = Array.from({ length: count }, () => createServer().listen(0, '127.0.0.1'));
  await Promise.all(servers.map((server) => once(server, 'listening')));
  const ports = servers.map((server) => server.address().port);
  await Promise.all(servers.map((server) => new Promise((resolve) => server.close(resolve))));
  return ports;
}

export function newFolder(t) {
  const folder = realpathSync(mkdtempSync(join(tmpdir(), 'verify-')));
  t.after(() => rmSync(folder, { recursive: true, force: true, maxRetries: 5 }));
  return folder;
}

export async function newProject(t, { dates = () => ({}) } = {}) {
  const gitEnvironment = {
    ...withoutRepository(process.env),
    GIT_CONFIG_GLOBAL: '/dev/null',
    GIT_CONFIG_SYSTEM: '/dev/null',
  };
  const outside = newFolder(t);
  const folder = join(outside, 'project');
  const origin = join(outside, 'origin.git');
  const git = (...rest) => {
    const env = { ...gitEnvironment, ...dates() };
    return execFileSync('git', rest, { cwd: folder, env, encoding: 'utf8' }).trim();
  };
  const write = (path, content) => {
    mkdirSync(dirname(join(folder, path)), { recursive: true });
    writeFileSync(join(folder, path), content);
  };
  const commit = (path, content) => {
    write(path, content);
    git('add', '--all');
    git('commit', '--quiet', '--message', `test(tools): write ${path}`);
  };

  mkdirSync(folder);
  git('init', '--quiet', '--bare', origin);
  git('init', '--quiet', '--initial-branch', 'main');
  git('config', 'user.name', 'Test');
  git('config', 'user.email', 'test@example.com');
  git('remote', 'add', 'origin', origin);
  for (const [path, content] of Object.entries(files)) write(path, content);
  commit('README.md', 'A project\n');
  git('push', '--quiet', 'origin', 'main');

  const [buildPort, ...ports] = await freePorts(3);
  return {
    folder,
    outside,
    ports,
    git,
    write,
    commit,

    async verify(stages, options = {}) {
      let output = '';
      const passes = await verify({
        all: false,
        base: 'origin/main',
        capacity: 4,
        environment: gitEnvironment,
        folder,
        ports,
        buildPort,
        signal: new AbortController().signal,
        stages,
        write: (text) => (output += text),
        ...options,
      });
      return { passes, output, last: output.trimEnd().split('\n').at(-1) };
    },

    start(stages, options = [], parent = process.execPath) {
      const [starter, ...before] = parent.split(' ');
      const child = spawn(starter, [...before, program, ...options], {
        env: {
          ...gitEnvironment,
          VERIFY_FIXTURE: JSON.stringify({ folder, stages, ports, buildPort }),
        },
        stdio: ['ignore', 'pipe', 'pipe'],
      });
      const run = { child, output: '', hasEnded: false };
      child.stdout.on('data', (text) => (run.output += text));
      child.stderr.on('data', (text) => (run.output += text));
      run.ended = new Promise((resolve) => {
        child.once('close', (code) => {
          run.hasEnded = true;
          resolve({ code, output: run.output, last: run.output.trimEnd().split('\n').at(-1) });
        });
      });
      t.after(() => child.kill('SIGKILL'));
      return run;
    },

    script(name, source) {
      const path = join(outside, `${name}.mjs`);
      writeFileSync(path, source);
      return `${process.execPath} ${path}`;
    },
  };
}
