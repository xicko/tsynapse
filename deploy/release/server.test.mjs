import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import {
  chmodSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { delimiter, join } from 'node:path';
import { test } from 'node:test';

import { checkHost, explainStatus, findHost, installOn, rememberHost } from './server.mjs';

const sha256sum = `if [ -x /usr/bin/sha256sum ]; then exec /usr/bin/sha256sum "$@"; fi
exec shasum -a 256 "$@"`;

function program(folder, name, script) {
  const path = join(folder, name);
  writeFileSync(path, `#!/bin/sh\n${script}\n`);
  chmodSync(path, 0o755);
}

function serverFor(t, { passes = 'exec', hub = 'exit 0', ends = '' } = {}) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-server-'));
  const [tools, remote, home, made] = ['tools', 'remote', 'home', 'made'].map((name) => {
    mkdirSync(join(folder, name));
    return join(folder, name);
  });
  program(remote, 'docker', 'exit "${DOCKER_STATUS:-0}"');
  program(remote, 'sha256sum', sha256sum);
  program(
    tools,
    'ssh',
    `[ "$1" = -- ] || exit 64
printf '%s\\n' "$2" >>'${folder}/hosts'
${passes} env -i HOME='${home}' DOCKER_STATUS="$DOCKER_STATUS" PATH='${remote}:/usr/bin:/bin' sh -c "$3"
${ends}`,
  );
  const release = join(made, 'tsynapse-1.2.3');
  mkdirSync(release);
  program(release, 'hub.sh', `echo "$1" >"$HOME/ran"\ncat >"$HOME/heard"\n${hub}`);
  writeFileSync(join(release, 'padding'), Buffer.alloc(300_000, 'tsynapse '));
  const archive = join(made, 'tsynapse-1.2.3.tar.gz');
  const packed = spawnSync('tar', ['-czf', archive, '-C', made, 'tsynapse-1.2.3']);
  assert.equal(packed.status, 0);

  const before = process.env.PATH;
  process.env.PATH = [tools, before].join(delimiter);
  t.after(() => {
    process.env.PATH = before;
    delete process.env.DOCKER_STATUS;
    rmSync(folder, { recursive: true, force: true });
  });
  return { archive, folder, home };
}

test('the server gets the release, installs it and keeps no copy', async (t) => {
  const { archive, folder, home } = serverFor(t);
  assert.equal(await installOn('me@hub', archive), 0);
  assert.equal(readFileSync(join(home, 'ran'), 'utf8'), 'install\n');
  assert.equal(readFileSync(join(home, 'heard'), 'utf8'), '');
  assert.deepEqual(readdirSync(home).sort(), ['heard', 'ran']);
  assert.equal(readFileSync(join(folder, 'hosts'), 'utf8'), 'me@hub\n');
});

test('what the installation ends with is passed on', async (t) => {
  const { archive, home } = serverFor(t, { hub: 'exit 7' });
  assert.equal(await installOn('hub', archive), 7);
  assert.deepEqual(readdirSync(home).sort(), ['heard', 'ran']);
  assert.match(explainStatus('hub', 7), /was not installed on hub/);
});

test('a release that stops halfway is not installed', async (t) => {
  const { archive, home } = serverFor(t, { passes: 'head -c 100 |', ends: 'exit 255' });
  const status = await installOn('hub', archive);
  assert.equal(status, 255);
  assert.ok(!existsSync(join(home, 'ran')));
  assert.deepEqual(readdirSync(home), []);
  assert.match(explainStatus('hub', status), /broke off.*hub\.sh status/);
});

test('a server that does not answer stops the release before the build', (t) => {
  serverFor(t);
  checkHost('hub');
  process.env.DOCKER_STATUS = '1';
  assert.throws(() => checkHost('hub'), /hub cannot be reached with ssh, or docker/);
});

test('the server is named once and is never an option of ssh', async (t) => {
  const { folder } = serverFor(t);
  const environment = {};
  await assert.rejects(findHost({ folder, environment }), /name the computer of the hub once/);
  await rememberHost(folder, 'me@hub.example.ts.net');
  assert.equal(await findHost({ folder, environment }), 'me@hub.example.ts.net');
  environment.TSYN_RELEASE_HOST = 'ssh://me@[fd7a::1]:22';
  assert.equal(await findHost({ folder, environment }), 'ssh://me@[fd7a::1]:22');
  assert.equal(await findHost({ named: 'another', folder, environment }), 'another');
  for (const named of ['-oProxyCommand=id', 'a b', 'a;id', '$(id)']) {
    await assert.rejects(findHost({ named, folder, environment }), /is not a name for ssh/);
  }
});
