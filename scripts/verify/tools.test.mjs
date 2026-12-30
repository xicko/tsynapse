import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import { chmodSync, mkdirSync, readFileSync, realpathSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:net';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { freePorts, newFolder } from './testing/project.mjs';
import { checkEnvironment, findMissing } from './tools.mjs';

const root = fileURLToPath(new URL('../..', import.meta.url));

function program(folder, name, source = 'exit 0') {
  mkdirSync(folder, { recursive: true });
  writeFileSync(join(folder, name), `#!/bin/sh\n${source}\n`);
  chmodSync(join(folder, name), 0o755);
}

test('settings of the hub and of a cache do not reach the checks', () => {
  const environment = checkEnvironment({
    PATH: '/usr/bin',
    HOME: '/home/someone',
    GIT_DIR: '/elsewhere/.git',
    TSYN_ENV: 'development',
    TSYN_TEST_DATABASE_URL: 'postgres://db.example.com/test',
    TURBO_CACHE: 'remote:rw',
    TURBO_FORCE: 'false',
    GOFLAGS: '-run=None',
    CI: 'false',
  });
  assert.equal(environment.GIT_DIR, undefined);
  assert.equal(environment.TSYN_ENV, undefined);
  assert.equal(environment.TURBO_CACHE, undefined);
  assert.equal(environment.TURBO_FORCE, 'true');
  assert.equal(environment.GOFLAGS, '-count=1 -trimpath');
  assert.equal(environment.CI, 'true');
  assert.equal(environment.HOME, '/home/someone');
  assert.equal(environment.TSYN_TEST_DATABASE_URL, 'postgres://db.example.com/test');
});

test('the setting that keeps .env files out reaches what Turborepo starts', () => {
  const turbo = join(root, 'node_modules/.bin/turbo');
  const plan = execFileSync(turbo, ['run', 'build', '--dry=json'], {
    cwd: root,
    encoding: 'utf8',
    env: checkEnvironment(process.env),
  });
  const { configured } = JSON.parse(plan).globalCacheInputs.environmentVariables;
  assert.deepEqual(
    configured.map((variable) => variable.split('=')[0]),
    ['EXPO_NO_DOTENV'],
  );
});

test('cargo is found in its own folder when it is not on the PATH', async (t) => {
  const home = newFolder(t);
  assert.deepEqual(await findMissing(['cargo'], checkEnvironment({ PATH: '/nowhere' }, home)), [
    'cargo is not installed, or not on the PATH',
  ]);
  program(join(home, '.cargo/bin'), 'cargo');
  assert.deepEqual(await findMissing(['cargo'], checkEnvironment({ PATH: '/nowhere' }, home)), []);
  program(join(home, 'elsewhere/bin'), 'other-cargo');
  const moved = checkEnvironment({ PATH: '/nowhere', CARGO_HOME: join(home, 'elsewhere') }, home);
  assert.deepEqual(await findMissing(['other-cargo'], moved), []);
});

test('a file that cannot be started is not a program', async (t) => {
  const folder = newFolder(t);
  writeFileSync(join(folder, 'make'), 'text');
  assert.equal((await findMissing(['make'], { PATH: folder })).length, 1);
});

test('pnpm stops with an older Node and names the one of the project', () => {
  const { engines, devEngines } = JSON.parse(readFileSync(join(root, 'package.json'), 'utf8'));
  assert.deepEqual(devEngines.runtime, { name: 'node', version: engines.node, onFail: 'error' });
});

test('docker needs its Compose plugin', async (t) => {
  const folder = newFolder(t);
  const missing = () => findMissing(['docker', 'compose'], { PATH: folder });
  assert.deepEqual(await missing(), ['docker is not installed, or not on the PATH']);
  program(folder, 'docker', `echo "unknown command: docker $1" >&2; exit 1`);
  assert.match((await missing())[0], /no Compose plugin, see https/);
  program(folder, 'docker', '[ "$*" = "compose version" ]');
  assert.deepEqual(await missing(), []);
});

test('Java has to be there, to answer and to be new enough', async (t) => {
  const home = newFolder(t);
  const missing = (environment) => findMissing(['java'], { PATH: '', ...environment });
  const java = (name, source) => {
    program(join(home, name, 'bin'), 'java', source);
    program(join(home, name, 'bin'), 'javac');
    return { JAVA_HOME: join(home, name) };
  };
  assert.match((await missing({ JAVA_HOME: '/nowhere' }))[0], /Java 17 .* no Java in \/nowhere/);
  const old = java('old', `echo 'openjdk version "11.0.2" 2019-01-15' >&2`);
  assert.match((await missing(old))[0], /Java 17 or newer is needed, .* is Java 11/);
  const broken = java('broken', 'exit 1');
  assert.match((await missing(broken))[0], /is not usable/);
  const recent = java('recent', `echo 'openjdk version "17.0.17" 2025-10-21' >&2`);
  assert.deepEqual(await missing(recent), []);
  const found = checkEnvironment({ PATH: join(home, 'recent/bin') }, home);
  assert.equal(found.JAVA_HOME, realpathSync(recent.JAVA_HOME));
  assert.deepEqual(await missing(found), []);
});

test('the Android SDK is found in its usual place or in ANDROID_HOME', async (t) => {
  const home = newFolder(t);
  const missing = (given) => findMissing(['android'], checkEnvironment(given, home));
  assert.match((await missing({}))[0], /ANDROID_HOME is not set/);
  assert.match((await missing({ ANDROID_HOME: '/nowhere' }))[0], /\/nowhere, which does not exist/);
  mkdirSync(join(home, 'Library/Android/sdk'), { recursive: true });
  assert.deepEqual(await missing({}), []);
});

test('Postgres has to answer', async (t) => {
  const [port] = await freePorts(1);
  const environment = {
    PATH: '',
    TSYN_TEST_DATABASE_URL: `postgres://me:secret@127.0.0.1:${port}/x`,
  };
  const [problem] = await findMissing(['postgres'], environment);
  assert.match(problem, new RegExp(`127\\.0\\.0\\.1:${port}, start it with pnpm server:db`));
  assert.doesNotMatch(problem, /secret/);
  const server = createServer().listen(port, '127.0.0.1');
  t.after(() => server.close());
  assert.deepEqual(await findMissing(['postgres'], environment), []);
});

test('the hub for development and the tests have a database of their own', async (t) => {
  const [port] = await freePorts(1);
  const address = `postgres://me:secret@127.0.0.1:${port}/x`;
  const [problem] = await findMissing(['database'], { PATH: '', TSYN_DATABASE_URL: address });
  assert.match(problem, new RegExp(`127\\.0\\.0\\.1:${port}, start it with pnpm server:db`));
  const server = createServer().listen(port, '127.0.0.1');
  t.after(() => server.close());
  for (const other of [address, 'postgres://me@/x?host=/run/postgresql', 'host=/run/postgresql']) {
    assert.deepEqual(await findMissing(['database'], { PATH: '', TSYN_DATABASE_URL: other }), []);
  }
});

test('the C compiler is the one that Go calls', async (t) => {
  const folder = newFolder(t);
  assert.match(
    (await findMissing(['compiler'], { PATH: folder }))[0],
    /^the C compiler \w+ is not/,
  );
  program(folder, 'own-cc');
  assert.deepEqual(await findMissing(['compiler'], { PATH: folder, CC: 'own-cc -m64' }), []);
});

test('a command says in one line what it needs, and does not start', () => {
  const needs = (...names) =>
    spawnSync(process.execPath, [join(root, 'scripts/need.mjs'), ...names], {
      encoding: 'utf8',
      env: { PATH: dirname(process.execPath) },
    });
  const { status, stdout, stderr } = needs('node', 'no-such-tool');
  assert.equal(status, 1);
  assert.equal(stdout, '');
  assert.equal(stderr, 'did not run: no-such-tool is not installed, or not on the PATH\n');
  assert.equal(needs('node').status, 0);
});
