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
  '-m': (_, name) => name === 'owner',
  '--dport': (packet, port) => packet.port === Number(port),
  '--sport': (packet, port) => packet.port === Number(port),
  '--uid-owner': (packet, uid) => packet.uid === Number(uid),
};
const tables = {
  mangle: ['PREROUTING', 'INPUT', 'FORWARD', 'OUTPUT', 'POSTROUTING'],
  filter: ['INPUT', 'FORWARD', 'OUTPUT'],
};
const clearedByNetd = [
  'mangle/INPUT',
  'mangle/FORWARD',
  'mangle/OUTPUT',
  'filter/INPUT',
  'filter/FORWARD',
];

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
    for (const folder of ['props', 'proc/net', 'data/adb/modules', 'dev', 'firewall']) {
      await mkdir(phone.path(folder), { recursive: true });
    }
    await phone.put('proc/net/tcp');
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

  async putScript(name, script) {
    await this.put(name, `#!/bin/sh\n${script}\n`);
    await chmod(this.path(name), 0o755);
  }

  whileWaiting(script) {
    return this.putScript('while-waiting', script);
  }

  runBeforeAdbListens(script) {
    return this.putScript('before-adb-listens', script);
  }

  environment() {
    return { PHONE: this.root, PATH: `${this.path('bin')}:/usr/bin:/bin` };
  }

  asTheAppRunsIt(...words) {
    const script = readFileSync(this.path('module/wireless-adb.sh'), 'utf8');
    return ['-c', script, 'sh', ...words.map(String)];
  }

  ask(...words) {
    const { stdout } = spawnSync('sh', this.asTheAppRunsIt(...words), {
      input: '',
      env: this.environment(),
      encoding: 'utf8',
    });
    return stdout.trim().split('\n');
  }

  runModuleScript(name) {
    execFileSync('sh', [this.path(`module/${name}`)], { env: this.environment() });
  }

  runTool(name, ...words) {
    execFileSync(this.path(`bin/${name}`), words.map(String), { env: this.environment() });
  }

  async openToEveryone(port = 5555) {
    await this.setProperties({ 'service.adb.tcp.port': port });
    this.runTool('setprop', 'ctl.restart', 'adbd');
  }

  async turnDebuggingOff() {
    await this.setProperties({ 'init.svc.adbd': 'stopped' });
    await this.put('proc/net/tcp6');
  }

  async restartZygote() {
    for (const tool of ['iptables', 'ip6tables']) {
      for (const chain of clearedByNetd) await this.put(`firewall/${tool}/${chain}`);
    }
  }

  async installModule(id, script) {
    await mkdir(this.path(`data/adb/modules/${id}`));
    await this.put(`data/adb/modules/${id}/module.prop`, `id=${id}\n`);
    await this.put(`data/adb/modules/${id}/service.sh`, script);
  }

  async turnOff() {
    await rm(this.path('firewall'), { recursive: true });
    for (const tool of ['iptables', 'ip6tables']) {
      for (const [table, chains] of Object.entries(tables)) {
        await mkdir(this.path(`firewall/${tool}/${table}`), { recursive: true });
        for (const chain of chains) await this.put(`firewall/${tool}/${table}/${chain}`);
      }
    }
    for (const file of ['proc/net/tcp6', 'props/service.adb.tcp.port', 'calls']) {
      await this.put(file);
    }
  }

  calls() {
    if (!this.has('calls')) return [];
    return readFileSync(this.path('calls'), 'utf8').split('\n').filter(Boolean);
  }

  listeners() {
    const lines = readFileSync(this.path('proc/net/tcp6'), 'utf8').split('\n').filter(Boolean);
    return lines.map((line) => {
      const words = line.trim().split(/\s+/);
      return { port: parseInt(words[1].split(':')[1], 16), uid: Number(words[7]) };
    });
  }

  isListening(port = 5555) {
    return this.listeners().some((each) => each.port === port && each.uid === 2000);
  }

  rules({ tool = 'iptables', table, chain, firewall = 'firewall' }) {
    const path = this.path(`${firewall}/${tool}/${table}/${chain}`);
    if (!existsSync(path)) return [];
    return readFileSync(path, 'utf8').split('\n').filter(Boolean).map(readRule);
  }

  passes(packet, { table, chain, ...where }) {
    const verdictOf = (name) => {
      for (const { target, applies } of this.rules({ table, chain: name, ...where })) {
        if (!applies(packet)) continue;
        if (target === 'RETURN') return undefined;
        const verdict = ['ACCEPT', 'DROP'].includes(target) ? target : verdictOf(target);
        if (verdict) return verdict;
      }
      return undefined;
    };
    return verdictOf(chain) !== 'DROP';
  }

  lets(packet, where = {}) {
    return (
      this.passes(packet, { ...where, table: 'mangle', chain: 'PREROUTING' }) &&
      this.passes(packet, { ...where, table: 'mangle', chain: 'INPUT' }) &&
      this.passes(packet, { ...where, table: 'filter', chain: 'INPUT' })
    );
  }

  letsAnswer(uid, port = 5555) {
    const packet = { uid, port };
    return (
      this.passes(packet, { table: 'mangle', chain: 'OUTPUT' }) &&
      this.passes(packet, { table: 'filter', chain: 'OUTPUT' })
    );
  }

  stop() {
    return rm(this.root, { recursive: true });
  }
}
