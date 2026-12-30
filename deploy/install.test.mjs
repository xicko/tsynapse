import assert from 'node:assert/strict';
import { spawn, spawnSync } from 'node:child_process';
import { generateKeyPairSync } from 'node:crypto';
import { once } from 'node:events';
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { text } from 'node:stream/consumers';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { gzipSync } from 'node:zlib';

import { packPrograms } from './release/contents.mjs';
import { gatherFiles } from './release/publish.mjs';

const version = '2026-01-02-abc';
const builtAt = 1_790_000_000;
const program = `#!/bin/sh
echo "$*" >>"$FAKE/ran"
if [ -s "$FAKE/late" ]; then
  sed -i.old 1d "$FAKE/late"
  echo 'tsyn: tailscale is not connected on this computer' >&2
  exit 1
fi
cat "$FAKE/hubs"
`;
const hubScript = '#!/bin/sh\necho "install $*" >>"$FAKE/ran"\n';
const tools = {
  uname: 'case $1 in -m) echo x86_64 ;; *) echo "${FAKE_SYSTEM:-Linux}" ;; esac',
  sw_vers: 'echo "${FAKE_MACOS:-15.1}"',
  sysctl: 'exit 1',
  sleep: 'exit 0',
  id: 'case $1 in -u) echo "${FAKE_ID:-1000}" ;; -un) echo ada ;; *) echo "${FAKE_GROUPS:-ada docker}" ;; esac',
  sg: 'echo "sg $1" >>"$FAKE/ran"; exec sh -c "$3"',
  systemctl: 'exit 0',
  tailscale: '[ -z "${FAKE_OFFLINE:-}" ]',
  docker:
    'if [ "$1" = compose ]; then [ -z "${FAKE_NO_COMPOSE:-}" ]; else [ -z "${FAKE_FORBIDDEN:-}" ]; fi',
  'apt-cache': '[ "$2" = "${FAKE_COMPOSE_PACKAGE:-}" ]',
  sudo: 'echo "sudo $*" >>"$FAKE/ran"',
};

function makeSigner() {
  const { privateKey, publicKey } = generateKeyPairSync('ed25519');
  const { x } = publicKey.export({ format: 'jwk' });
  const raw = Buffer.from(x, 'base64url').toString('base64');
  return { key: privateKey, publicKey: raw, lists: [] };
}

class Trial {
  constructor(t) {
    this.folder = mkdtempSync(join(tmpdir(), 'tsynapse install '));
    t.after(() => rmSync(this.folder, { recursive: true, force: true }));
    this.home = join(this.folder, 'home');
    this.signer = makeSigner();
    for (const name of ['home', 'tools', 'fake', 'online', 'hub/api/v1']) {
      mkdirSync(join(this.folder, name), { recursive: true });
    }
    for (const [name, script] of Object.entries(tools)) {
      writeFileSync(join(this.folder, 'tools', name), `#!/bin/sh\n${script}\n`, { mode: 0o755 });
    }
    writeFileSync(
      join(this.folder, 'hub/api/v1/install.sh'),
      'echo "node $*" >>"$FAKE/ran"\numask >"$FAKE/mask"\n',
    );
    this.hubs();
  }

  hubs(...addresses) {
    const lines = addresses.map((address, index) => `${address} computer-${index}\n`);
    writeFileSync(join(this.folder, 'fake', 'hubs'), lines.join(''));
  }

  get hub() {
    return `file://${encodeURI(join(this.folder, 'hub'))}`;
  }

  async publish({ as = version, signer = this.signer } = {}) {
    const built = join(this.folder, 'built');
    const release = join(built, `tsynapse-${as}`);
    mkdirSync(join(built, 'programs'), { recursive: true });
    mkdirSync(release, { recursive: true });
    for (const system of ['linux-amd64', 'darwin-amd64', 'darwin-amd64-macos12']) {
      writeFileSync(
        join(built, 'programs', `tsyn-${system}`),
        program.replace('ran"', `ran-${system}"`),
      );
    }
    writeFileSync(join(built, 'programs', 'programs.json'), this.madeBy(signer));
    await packPrograms(join(built, 'programs'));
    writeFileSync(join(release, 'hub.sh'), hubScript, { mode: 0o755 });
    const archive = join(built, `tsynapse-${as}.tar.gz`);
    spawnSync('tar', ['-czf', archive, '-C', built, `tsynapse-${as}`]);
    this.online = join(this.folder, 'online', `v${version}`);
    return gatherFiles({
      ...{ programs: join(built, 'programs'), archive, folder: this.online, version: as, signer },
    });
  }

  madeBy({ publicKey }, time = builtAt) {
    const statement = JSON.stringify({ builtAt: time, version });
    return `${JSON.stringify({ statement, publicKey }, null, 2)}\n`;
  }

  get script() {
    return readFileSync(join(this.online, 'install.sh'), 'utf8');
  }

  change(name, content) {
    writeFileSync(join(this.online, name), content);
  }

  async run(options = [], { script = this.script, ...environment } = {}) {
    const child = spawn('sh', ['-s', '--', ...options], {
      detached: true,
      env: {
        ...process.env,
        PATH: `${join(this.folder, 'tools')}:${process.env.PATH}`,
        HOME: this.home,
        FAKE: join(this.folder, 'fake'),
        TSYNAPSE_DOWNLOADS: `file://${encodeURI(join(this.folder, 'online'))}`,
        ...environment,
      },
    });
    child.stdin.on('error', () => undefined);
    child.stdin.end(script);
    const [output, problems, [status]] = await Promise.all([
      text(child.stdout),
      text(child.stderr),
      once(child, 'close'),
    ]);
    return { status, output: output + problems };
  }

  get ran() {
    const folder = join(this.folder, 'fake');
    return readdirSync(folder)
      .filter((name) => name.startsWith('ran'))
      .sort()
      .map((name) => `${name}: ${readFileSync(join(folder, name), 'utf8').trim()}`);
  }

  isUntouched() {
    return this.ran.length === 0 && readdirSync(this.home).length === 0;
  }
}

const search = 'find-hub --plain';
const searched = `ran-linux-amd64: ${search}`;
const searchedInVain = `ran-linux-amd64: ${Array(4).fill(search).join('\n')}`;

test('the only hub of the tailnet gets this computer, with the options of the command', async (t) => {
  const trial = new Trial(t);
  await trial.publish();
  trial.hubs(trial.hub);
  const { status, output } = await trial.run(['--capabilities', 'battery,files']);
  assert.equal(status, 0, output);
  assert.match(output, /found your hub on computer-0/);
  assert.deepEqual(trial.ran, ['ran: node --capabilities battery,files', searched]);
  const mask = readFileSync(join(trial.folder, 'fake', 'mask'), 'utf8').trim();
  assert.equal(Number.parseInt(mask, 8), process.umask());
  assert.deepEqual(readdirSync(trial.home), []);
});

test('a tailnet that was just connected gets some time to answer', async (t) => {
  const trial = new Trial(t);
  await trial.publish();
  trial.hubs(trial.hub);
  const late = join(trial.folder, 'fake', 'late');
  writeFileSync(late, 'not\nyet\n');
  const { status, output } = await trial.run();
  assert.equal(status, 0, output);
  assert.equal(trial.ran[0], 'ran: node');
  writeFileSync(late, 'never\n'.repeat(9));
  assert.match((await trial.run()).output, /could not be asked.+tailscale is not connected/);
});

test('a Mac gets the program for its system', async (t) => {
  for (const [macos, name] of [
    ['15.1', 'darwin-amd64'],
    ['12.7.6', 'darwin-amd64-macos12'],
  ]) {
    const trial = new Trial(t);
    await trial.publish();
    trial.hubs(trial.hub);
    const { status, output } = await trial.run([], { FAKE_SYSTEM: 'Darwin', FAKE_MACOS: macos });
    assert.equal(status, 0, output);
    assert.deepEqual(trial.ran, ['ran: node', `ran-${name}: find-hub --plain`]);
  }
});

test('with several hubs one has to be named', async (t) => {
  const trial = new Trial(t);
  await trial.publish();
  trial.hubs(trial.hub, 'http://100.64.0.9:7420');
  const asked = await trial.run();
  assert.equal(asked.status, 1);
  assert.match(asked.output, /computer-0[\s\S]+100\.64\.0\.9:7420 computer-1[\s\S]+--hub http/);
  const named = await trial.run(['--hub', trial.hub]);
  assert.equal(named.status, 0, named.output);
  const strange = await trial.run(['--hub', 'http://192.0.2.1:7420']);
  assert.match(strange.output, /no hub of your tailnet answers at http:\/\/192\.0\.2\.1:7420/);
});

const isOpenSSL3 = /^OpenSSL [3-9]/.test(
  spawnSync('openssl', ['version'], { encoding: 'utf8' }).stdout,
);

test('without ssh-keygen openssl checks the same signature', { skip: !isOpenSSL3 }, async (t) => {
  const trial = new Trial(t);
  writeFileSync(join(trial.folder, 'tools', 'ssh-keygen'), '#!/bin/sh\nexit 1\n', { mode: 0o755 });
  await trial.publish();
  trial.hubs(trial.hub);
  const { script } = trial;
  const whole = await trial.run();
  assert.equal(whole.status, 0, whole.output);
  const before = trial.ran;
  await trial.publish({ signer: makeSigner() });
  assert.match((await trial.run([], { script })).output, /not signed by its maker/);
  await trial.publish();
  trial.change('SHA256SUMS', `${readFileSync(join(trial.online, 'SHA256SUMS'))}x`);
  assert.match((await trial.run()).output, /not signed by its maker/);
  writeFileSync(join(trial.folder, 'tools', 'openssl'), '#!/bin/sh\nexit 1\n', { mode: 0o755 });
  assert.match((await trial.run()).output, /Install OpenSSH 8\.1 or OpenSSL 3/);
  assert.deepEqual(trial.ran, before);
});

test('nothing runs when a file, the list or its maker is another one', async (t) => {
  const cases = {
    'a changed program': [
      (trial) => trial.change('tsyn-linux-amd64.gz', gzipSync(`${program}# changed`)),
      /damaged or was changed/,
    ],
    'a changed list': [
      (trial) => trial.change('SHA256SUMS', `${readFileSync(join(trial.online, 'SHA256SUMS'))}x`),
      /not signed by its maker/,
    ],
    'a changed signature': [
      (trial) => {
        const lines = readFileSync(join(trial.online, 'SHA256SUMS.sig'), 'utf8').split('\n');
        const last = lines.length - 3;
        lines[last] = lines[last].replace(/^./, (sign) => (sign === 'A' ? 'B' : 'A'));
        trial.change('SHA256SUMS.sig', lines.join('\n'));
      },
      /not signed by its maker/,
    ],
    'the list of a stranger': [
      async (trial) => {
        const { script } = trial;
        await trial.publish({ signer: makeSigner() });
        return script;
      },
      /not signed by its maker/,
    ],
    'an older release in its place': [
      async (trial) => {
        const { script } = trial;
        await trial.publish({ as: '2025-01-01-old' });
        return script;
      },
      /belongs to another release/,
    ],
    'no signature': [
      (trial) => rmSync(join(trial.online, 'SHA256SUMS.sig')),
      /did not arrive whole/,
    ],
  };
  for (const [name, [disturb, reason]] of Object.entries(cases)) {
    const trial = new Trial(t);
    await trial.publish();
    trial.hubs(trial.hub);
    const script = (await disturb(trial)) ?? trial.script;
    const { status, output } = await trial.run([], { script });
    assert.equal(status, 1, name);
    assert.match(output, reason, name);
    assert.ok(trial.isUntouched(), `${name}: ${trial.ran}`);
  }
});

test('a download that breaks off in the middle runs nothing', async (t) => {
  for (const cut of ['SHA256SUMS', 'SHA256SUMS.sig', 'tsyn-linux-amd64.gz']) {
    const trial = new Trial(t);
    await trial.publish();
    const server = createServer(({ url }, response) => {
      const name = url.split('/').at(-1);
      const content = readFileSync(join(trial.online, name));
      response.setHeader('Content-Length', content.length);
      if (name !== cut) return response.end(content);
      response.write(content.subarray(0, content.length / 2), () => response.destroy());
    });
    await once(server.listen(0, '127.0.0.1'), 'listening');
    const downloads = `http://127.0.0.1:${server.address().port}`;
    const { status, output } = await trial.run([], { TSYNAPSE_DOWNLOADS: downloads });
    server.close();
    assert.equal(status, 1, cut);
    assert.match(output, new RegExp(`${cut.replaceAll('.', '\\.')} did not arrive whole`));
    assert.ok(trial.isUntouched(), cut);
  }
});

test('a script that arrived only in part does nothing', async (t) => {
  const trial = new Trial(t);
  await trial.publish();
  trial.hubs(trial.hub);
  const { script } = trial;
  const end = script.lastIndexOf('main "$@"');
  for (let length = 1; length < end; length += 397) {
    await trial.run([], { script: script.slice(0, length) });
    assert.ok(trial.isUntouched(), `the first ${length} characters`);
  }
  await trial.run([], { script: script.slice(0, end) });
  assert.ok(trial.isUntouched(), 'all but the last line');
});

test('without a hub it offers one, and installs it only after a yes', async (t) => {
  const trial = new Trial(t);
  await trial.publish();
  const asked = await trial.run();
  assert.equal(asked.status, 1);
  assert.match(
    asked.output,
    /no hub on your tailnet yet[\s\S]+nothing was installed[\s\S]+--as-hub/,
  );
  assert.deepEqual(trial.ran, [searchedInVain]);
  const wanted = await trial.run(['--as-hub', '--login', 'me@example.com']);
  assert.equal(wanted.status, 0, wanted.output);
  assert.equal(trial.ran[0], 'ran: install install me@example.com');
  assert.deepEqual(readdirSync(trial.home), []);
});

test('a Mac cannot be the hub', async (t) => {
  const trial = new Trial(t);
  await trial.publish();
  const { status, output } = await trial.run(['--as-hub'], { FAKE_SYSTEM: 'Darwin' });
  assert.equal(status, 1);
  assert.match(output, /needs a Linux computer that is always on/);
});

test('a step that needs root is named and not run without a yes', async (t) => {
  const cases = [
    [{ FAKE_OFFLINE: 'yes' }, /Tailscale is not connected\. This needs root: sudo tailscale up/],
    [
      { FAKE_FORBIDDEN: 'yes', FAKE_GROUPS: 'ada' },
      /can do everything on this computer\. This needs root: sudo usermod -aG docker/,
    ],
    [
      { FAKE_NO_COMPOSE: 'yes', FAKE_COMPOSE_PACKAGE: 'docker-compose-v2' },
      /which starts the hub\. This needs root: sudo apt-get install --yes docker-compose-v2/,
    ],
  ];
  for (const [environment, reason] of cases) {
    const trial = new Trial(t);
    await trial.publish();
    const { status, output } = await trial.run(['--as-hub'], environment);
    assert.equal(status, 1);
    assert.match(output, reason);
    assert.match(output, /run that line yourself/);
    assert.ok(!trial.ran.some((line) => line.includes('sudo')));
  }
});

test('a hub without Docker Compose is told so before its release is downloaded', async (t) => {
  const trial = new Trial(t);
  await trial.publish();
  const { status, output } = await trial.run(['--as-hub'], { FAKE_NO_COMPOSE: 'yes' });
  assert.equal(status, 1);
  assert.match(output, /needs Docker Compose.+docs\.docker\.com\/compose\/install/);
  assert.doesNotMatch(output, /downloading tsynapse-/);
});

test('an account that may use Docker only after the next login gets its hub now', async (t) => {
  const trial = new Trial(t);
  await trial.publish();
  const options = ['--as-hub', '--login', 'me@example.com'];
  const { status, output } = await trial.run(options, { FAKE_FORBIDDEN: 'yes' });
  assert.equal(status, 0, output);
  assert.equal(trial.ran[0], 'ran: sg docker\ninstall install me@example.com');
  assert.match(output, /log in again before you use .+hub\.sh/);
});

test('the hub of this computer is updated only to a newer release of the same maker', async (t) => {
  const trial = new Trial(t);
  await trial.publish();
  trial.hubs(trial.hub);
  const releases = join(trial.home, 'tsynapse', 'releases', 'v1');
  mkdirSync(releases, { recursive: true });
  writeFileSync(join(trial.home, 'tsynapse', '.env'), 'TSYNAPSE_VERSION=v1\n');
  const isBuilt = (signer, time) =>
    writeFileSync(join(releases, 'programs.json'), trial.madeBy(signer, time));
  isBuilt(trial.signer, builtAt - 1);
  const asked = await trial.run();
  assert.equal(asked.status, 1);
  assert.match(
    asked.output,
    /has version v1, and this is 2026-01-02-abc[\s\S]+nothing was changed/,
  );
  assert.deepEqual(trial.ran, []);
  assert.equal((await trial.run(['--as-hub'])).status, 0);
  assert.deepEqual(trial.ran, ['ran: install install']);
  for (const [signer, time] of [
    [trial.signer, builtAt],
    [trial.signer, builtAt + 1],
    [trial.signer, undefined],
    [makeSigner(), builtAt - 1],
  ]) {
    rmSync(join(trial.folder, 'fake', 'ran'));
    isBuilt(signer, time);
    if (time === undefined) writeFileSync(join(releases, 'programs.json'), '{}\n');
    const { status, output } = await trial.run(['--as-hub']);
    assert.equal(status, 0, output);
    assert.equal(trial.ran[0], 'ran: node', output);
  }
});

test('the source of the script and root install nothing', async (t) => {
  const trial = new Trial(t);
  await trial.publish();
  const source = readFileSync(fileURLToPath(new URL('../install.sh', import.meta.url)), 'utf8');
  assert.match((await trial.run([], { script: source })).output, /is the source of the script/);
  assert.match((await trial.run([], { FAKE_ID: '0' })).output, /as your own user, without sudo/);
  assert.ok(trial.isUntouched());
  assert.ok(!existsSync(join(trial.home, 'tsynapse')));
});
