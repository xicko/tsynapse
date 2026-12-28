import assert from 'node:assert/strict';
import { spawn, spawnSync } from 'node:child_process';
import { once } from 'node:events';
import {
  chmodSync,
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from 'node:fs';
import { constants, tmpdir } from 'node:os';
import { join } from 'node:path';
import { text } from 'node:stream/consumers';
import { setTimeout as pause } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';

import { writeChecksums } from '../release/contents.mjs';

const deploy = fileURLToPath(new URL('..', import.meta.url));
const docker = fileURLToPath(new URL('docker.mjs', import.meta.url));
const disk = fileURLToPath(new URL('disk.mjs', import.meta.url));
const tailscale = `
[ -z "\${FAKE_OFFLINE:-}" ] || exit 1
case "$*" in
  'ip -4') echo 100.64.0.1 ;;
  'whois --json 100.64.0.1') printf '{\\n  "Node": {\\n    "ID": 7,\\n    "StableID": "%s"\\n  },\\n  "UserProfile": {\\n    "LoginName": "%s",\\n' "\${FAKE_DEVICE:-nHUB1CNTRL}" "\${FAKE_OWNER:-me@example.com}" ;;
  status)
    [ -z "\${FAKE_STOPPED:-}" ] || { echo 'Tailscale is stopped.' && exit 1; }
    echo '100.64.0.1  hub  me@  linux  -'
    ;;
  *) exit 1 ;;
esac`;
const macAppName = 'tsynapse-darwin-arm64.app.tar.gz';
const tools = {
  uname: 'echo "${FAKE_SYSTEM:-Linux}"',
  tailscale,
  flock: 'exit 0',
  crontab: 'cat "$FAKE_DOCKER/crontab" 2>/dev/null',
  df: `printf 'Filesystem 1024-blocks Used Available Capacity Mounted on\\n/dev/disk 1 100000000 1 %s 50%% /\\n' "$('${process.execPath}' '${disk}')"`,
  systemctl: '[ -z "${FAKE_DISABLED:-}" ]',
  docker: `exec '${process.execPath}' '${docker}' "$@"`,
};

export class Computer {
  constructor(test) {
    this.folder = mkdtempSync(join(tmpdir(), 'tsynapse hub '));
    test.after(() => rmSync(this.folder, { recursive: true, force: true }));
    this.home = join(this.folder, 'home', 'tsynapse');
    this.tools = join(this.folder, 'tools');
    mkdirSync(this.tools);
    mkdirSync(join(this.folder, 'home'));
    for (const [name, script] of Object.entries(tools)) {
      writeFileSync(join(this.tools, name), `#!/bin/sh\n${script}\n`, { mode: 0o755 });
    }
    writeFileSync(join(this.folder, 'postgres'), '');
    this.docker = {
      images: [],
      tagged: '[]',
      loose: [],
      stuck: [],
      opened: {},
      schemas: {},
      unfit: [],
      halfFit: [],
      older: [],
      kept: {},
      size: 1000,
      free: null,
      broken: [],
      security: '[name=seccomp]',
      engine: '29.1.0',
      running: null,
      data: null,
    };
  }

  replaceTool(name, script) {
    writeFileSync(join(this.tools, name), `#!/bin/sh\n${script(tools[name])}\n`);
  }

  get docker() {
    return JSON.parse(readFileSync(join(this.folder, 'state.json'), 'utf8'));
  }

  set docker(state) {
    writeFileSync(join(this.folder, 'state.json'), JSON.stringify(state));
  }

  change(changes) {
    this.docker = { ...this.docker, ...changes };
  }

  write(note) {
    const { data } = this.docker;
    this.change({ data: { ...data, notes: [...data.notes, note] } });
  }

  writePrograms(folder, version, { signer = 'key', macApp, files = {} } = {}) {
    const apps = macApp ? [{ name: macAppName, version: macApp }] : [];
    mkdirSync(join(folder, 'programs'), { recursive: true });
    const list = JSON.stringify({ version, programs: [], apps, publicKey: signer }, null, 2);
    writeFileSync(join(folder, 'programs', 'programs.json'), list);
    if (macApp) writeFileSync(join(folder, 'programs', macAppName), macApp);
    for (const [name, content] of Object.entries(files))
      writeFileSync(join(folder, 'programs', name), content);
  }

  async macApp(version, made) {
    const folder = join(this.folder, `tsynapse-macos-${version}`);
    this.writePrograms(folder, version, { macApp: version, ...made });
    for (const file of ['hub.sh', 'backups.sh', 'image.sh', 'macos.sh']) {
      copyFileSync(join(deploy, file), join(folder, file));
    }
    writeFileSync(join(folder, 'VERSION'), `${version}\n`);
    chmodSync(join(folder, 'hub.sh'), 0o755);
    await writeChecksums(folder);
    return folder;
  }

  offeredToMacs() {
    const file = join(this.home, 'macos', macAppName);
    if (!existsSync(join(this.home, 'macos', 'programs.json'))) return undefined;
    return readFileSync(file, 'utf8');
  }

  async release(version, made) {
    const folder = join(this.folder, `tsynapse-${version}`);
    this.writePrograms(folder, version, made);
    mkdirSync(join(folder, 'web'));
    for (const file of [
      'compose.yml',
      'image.conf',
      'hub.sh',
      'backups.sh',
      'image.sh',
      'macos.sh',
    ]) {
      copyFileSync(join(deploy, file), join(folder, file));
    }
    writeFileSync(join(folder, 'VERSION'), `${version}\n`);
    writeFileSync(join(folder, 'web', 'index.html'), version);
    chmodSync(join(folder, 'hub.sh'), 0o755);
    await writeChecksums(folder);
    return folder;
  }

  get environment() {
    return {
      PATH: `${this.tools}:/usr/bin:/bin:/usr/sbin:/sbin`,
      HOME: join(this.folder, 'home'),
      FAKE_DOCKER: this.folder,
    };
  }

  run(script, options, environment = {}) {
    const { status, stdout, stderr } = spawnSync(script, options, {
      encoding: 'utf8',
      env: { ...this.environment, ...environment },
    });
    return { status, output: stdout + stderr };
  }

  async interrupt(signal, shell, script, options) {
    const command = spawn(shell, [script, ...options], {
      detached: true,
      env: this.environment,
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    const output = Promise.all([text(command.stdout), text(command.stderr)]);
    const ended = once(command, 'exit');
    rmSync(join(this.folder, 'saving'), { force: true });
    while (!this.isSaving()) {
      if (command.exitCode !== null) throw new Error((await output).join(''));
      await pause(10);
    }
    process.kill(-command.pid, signal);
    const [status] = await ended;
    return {
      interrupted: status === 128 + constants.signals[signal],
      output: (await output).join(''),
    };
  }

  async install(version, ...options) {
    const folder = await this.release(version);
    return this.run(join(folder, 'hub.sh'), ['install', ...options]);
  }

  hub(...options) {
    return this.run(join(this.home, 'hub.sh'), options);
  }

  read(name) {
    return readFileSync(join(this.home, name), 'utf8');
  }

  mode(name) {
    return (statSync(join(this.home, name)).mode & 0o777).toString(8);
  }

  setting(name) {
    return new RegExp(`^${name}=(.*)$`, 'm').exec(this.read('.env'))?.[1];
  }

  calls() {
    return readFileSync(join(this.folder, 'calls'), 'utf8').trim().split('\n');
  }

  get postgres() {
    return readFileSync(join(this.folder, 'postgres'), 'utf8').split('\n').filter(Boolean);
  }

  backups() {
    const folder = join(this.home, 'backups');
    return existsSync(folder) ? readdirSync(folder).sort() : [];
  }

  isSaving() {
    if (existsSync(join(this.folder, 'saving'))) return true;
    const folder = join(this.home, 'backups');
    return this.backups().some(
      (name) => name.endsWith('.part') && statSync(join(folder, name)).size > 0,
    );
  }

  addBackup(name) {
    writeFileSync(join(this.home, 'backups', name), JSON.stringify({ notes: [], schema: 1 }));
  }

  savedNotes(name) {
    return JSON.parse(this.docker.kept[name] ?? this.read(join('backups', name))).notes;
  }

  kept() {
    return Object.keys(this.docker.kept).sort();
  }
}

export const login = 'me@example.com';

export function succeeded({ status, output }) {
  assert.equal(status, 0, output);
  return output;
}

export function refused({ status, output }, reason) {
  assert.notEqual(status, 0, output);
  assert.match(output, reason);
  return output;
}

export async function computerWith(test, ...versions) {
  const computer = new Computer(test);
  for (const version of versions) succeeded(await computer.install(version, login));
  return computer;
}
