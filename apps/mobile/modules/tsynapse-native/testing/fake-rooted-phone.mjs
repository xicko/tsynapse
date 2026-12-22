import { execFileSync, spawnSync } from 'node:child_process';
import { chmod, cp, mkdir, mkdtemp, readFile, rm, symlink, writeFile } from 'node:fs/promises';
import { existsSync, readFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const here = import.meta.dirname;
const moduleSources = join(here, '../android/src/main/magisk');
const realPaths = ['/data/adb', '/proc/net', '/dev/tsynapse'];

const matches = {
  '-i': (packet, name) => new RegExp(`^${name.replace('+', '.*')}$`).test(packet.on),
  '-s': (packet, range) => isInside(packet.from, range),
  '-d': (packet, range) => isInside(packet.to, range),
  '-p': (_, protocol) => protocol === 'tcp',
  '--dport': (packet, port) => packet.port === Number(port),
};

function toNumber(address) {
  return address.split('.').reduce((all, part) => all * 256 + Number(part), 0);
}

function isInside(address, range) {
  const [start, bits = '32'] = range.split('/');
  const size = 2 ** (32 - Number(bits));
  return Math.floor(toNumber(address) / size) === Math.floor(toNumber(start) / size);
}

function readRule(line) {
  const words = line.split(' ');
  const conditions = [];
  let target;
  while (words.length > 0) {
    const negated = words[0] === '!' && words.shift() === '!';
    const [option, value] = words.splice(0, 2);
    if (option === '-j') target = value;
    else conditions.push((packet) => matches[option](packet, value) !== negated);
  }
  return { target, applies: (packet) => conditions.every((condition) => condition(packet)) };
}

export class FakeRootedPhone {
  static async start() {
    const root = await mkdtemp(join(tmpdir(), 'tsynapse-phone-'));
    const phone = new FakeRootedPhone(root);
    await cp(join(here, 'phone-bin'), join(root, 'bin'), { recursive: true });
    await symlink('iptables', join(root, 'bin/ip6tables'));
    for (const folder of ['props', 'proc/net', 'data/adb/modules', 'apps', 'dev', 'firewall']) {
      await mkdir(phone.path(folder), { recursive: true });
    }
    for (const file of ['proc/net/tcp', 'apps/com.xicko.tsynapse']) await phone.put(file);
    await phone.turnOff();
    await phone.setProperties({
      'ro.adb.secure': '1',
      'init.svc.adbd': 'running',
      'sys.boot_completed': '1',
    });
    await phone.unpackModule();
    return phone;
  }

  constructor(root) {
    this.root = root;
  }

  path(name) {
    return join(this.root, name);
  }

  put(name, content = '') {
    return writeFile(this.path(name), content);
  }

  has(name) {
    return existsSync(this.path(name));
  }

  async setProperties(properties) {
    for (const [name, value] of Object.entries(properties)) {
      await this.put(`props/${name}`, `${value}\n`);
    }
  }

  async unpackModule() {
    await mkdir(this.path('module'));
    for (const name of ['service.sh', 'uninstall.sh', 'wireless-adb.sh']) {
      const source = await readFile(join(moduleSources, name), 'utf8');
      const moved = realPaths.reduce(
        (text, path) => text.replaceAll(path, this.path(path)),
        source,
      );
      await this.put(`module/${name}`, moved);
    }
  }

  async whileWaiting(script) {
    await this.put('while-waiting', `#!/bin/sh\n${script}\n`);
    await chmod(this.path('while-waiting'), 0o755);
  }

  environment() {
    return { PHONE: this.root, PATH: `${this.path('bin')}:/usr/bin:/bin` };
  }

  ask(...words) {
    const { stdout } = spawnSync('sh', ['-s', '--', ...words], {
      input: readFileSync(this.path('module/wireless-adb.sh')),
      env: this.environment(),
      encoding: 'utf8',
    });
    return stdout.trim().split('\n');
  }

  runModuleScript(name) {
    execFileSync('sh', [this.path(`module/${name}`)], { env: this.environment() });
  }

  async openToEveryone() {
    await this.setProperties({ 'service.adb.tcp.port': '5555' });
    execFileSync(this.path('bin/setprop'), ['ctl.restart', 'adbd'], { env: this.environment() });
  }

  async turnOff() {
    await rm(this.path('firewall'), { recursive: true });
    for (const tables of ['iptables', 'ip6tables']) {
      await mkdir(this.path(`firewall/${tables}`), { recursive: true });
      await this.put(`firewall/${tables}/INPUT`);
    }
    for (const file of ['proc/net/tcp6', 'props/service.adb.tcp.port', 'calls']) {
      await this.put(file);
    }
  }

  calls() {
    if (!this.has('calls')) return [];
    return readFileSync(this.path('calls'), 'utf8').split('\n').filter(Boolean);
  }

  isListening() {
    return readFileSync(this.path('proc/net/tcp6'), 'utf8').includes(':15B3 ');
  }

  rules(tables, firewall = 'firewall') {
    const read = (chain) => {
      const path = this.path(`${firewall}/${tables}/${chain}`);
      if (!existsSync(path)) return [];
      return readFileSync(path, 'utf8').split('\n').filter(Boolean).map(readRule);
    };
    return { read };
  }

  lets(packet, { tables = 'iptables', firewall = 'firewall' } = {}) {
    const { read } = this.rules(tables, firewall);
    const passes = (chain) => {
      for (const { target, applies } of read(chain)) {
        if (!applies(packet)) continue;
        if (target === 'DROP') return false;
        if (target === 'ACCEPT') return true;
        if (!passes(target)) return false;
      }
      return true;
    };
    return passes('INPUT');
  }

  stop() {
    return rm(this.root, { recursive: true });
  }
}
