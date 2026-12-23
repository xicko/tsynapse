import { spawnSync } from 'node:child_process';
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
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

import { writeChecksums } from '../release/contents.mjs';

const deploy = fileURLToPath(new URL('..', import.meta.url));
const docker = fileURLToPath(new URL('docker.mjs', import.meta.url));
const tools = {
  uname: 'echo "${FAKE_SYSTEM:-Linux}"',
  tailscale: '[ -z "${FAKE_OFFLINE:-}" ] && echo 100.64.0.1',
  flock: 'exit 0',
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
    this.docker = {
      images: [],
      schemas: {},
      unfit: [],
      broken: [],
      security: '[name=seccomp]',
      engine: '29.1.0',
      running: null,
      data: null,
    };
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

  async release(version) {
    const folder = join(this.folder, `tsynapse-${version}`);
    mkdirSync(join(folder, 'programs'), { recursive: true });
    mkdirSync(join(folder, 'web'));
    for (const file of ['compose.yml', 'Dockerfile', 'hub.sh']) {
      copyFileSync(join(deploy, file), join(folder, file));
    }
    writeFileSync(join(folder, 'VERSION'), `${version}\n`);
    writeFileSync(join(folder, 'web', 'index.html'), version);
    chmodSync(join(folder, 'hub.sh'), 0o755);
    await writeChecksums(folder);
    return folder;
  }

  run(script, options, environment = {}) {
    const { status, stdout, stderr } = spawnSync(script, options, {
      encoding: 'utf8',
      env: {
        PATH: `${this.tools}:/usr/bin:/bin:/usr/sbin:/sbin`,
        HOME: join(this.folder, 'home'),
        FAKE_DOCKER: this.folder,
        ...environment,
      },
    });
    return { status, output: stdout + stderr };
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

  backups() {
    const folder = join(this.home, 'backups');
    return existsSync(folder) ? readdirSync(folder).sort() : [];
  }

  savedNotes(name) {
    return JSON.parse(this.read(join('backups', name))).notes;
  }
}
