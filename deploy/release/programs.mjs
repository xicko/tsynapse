import { readFile } from 'node:fs/promises';
import { join } from 'node:path';

const versionPackage = 'github.com/xicko/tsynapse/server/internal/version';
const versionPattern = /^[0-9A-Za-z][0-9A-Za-z._-]{0,99}$/;
const oldMac = { suffix: '-macos12', minimumSystem: '12.0', modules: 'monterey/go.mod' };

export const programs = [
  { os: 'linux', arch: 'amd64' },
  { os: 'linux', arch: 'arm64' },
  { os: 'darwin', arch: 'amd64' },
  { os: 'darwin', arch: 'arm64' },
  { os: 'darwin', arch: 'amd64', ...oldMac },
  { os: 'darwin', arch: 'arm64', ...oldMac },
  { os: 'windows', arch: 'amd64' },
  { os: 'windows', arch: 'arm64' },
].map((program) => ({ ...program, name: fileName(program) }));

function fileName({ os, arch, suffix = '' }) {
  return `tsyn-${os}-${arch}${suffix}${os === 'windows' ? '.exe' : ''}`;
}

export function checkVersion(version) {
  if (!versionPattern.test(version)) throw new Error(`${version} cannot be a version`);
  return version;
}

export async function goVersionOf(modules) {
  const [, version] = /^go (\S+)$/m.exec(await readFile(modules, 'utf8')) ?? [];
  if (!version) throw new Error(`${modules} names no version of Go`);
  return version;
}

export async function goBuild({ program, version, builtAt, server, folder }) {
  const { os, arch, name, modules } = program;
  if (!Number.isSafeInteger(builtAt) || builtAt <= 0) throw new Error('a build needs its time');
  const settings = `-ldflags=-s -w -X ${versionPackage}.release=${checkVersion(version)} -X ${versionPackage}.builtAt=${builtAt}`;
  const command = ['build', '-trimpath', settings, '-o', join(folder, name)];
  const environment = { GOOS: os, GOARCH: arch, CGO_ENABLED: '0' };
  if (modules) {
    command.push(`-modfile=${modules}`);
    environment.GOTOOLCHAIN = `go${await goVersionOf(join(server, modules))}`;
  }
  return { command: [...command, './cmd/tsyn'], environment };
}
