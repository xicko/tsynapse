import { join } from 'node:path';

const targets = new Map([
  ['aarch64-apple-darwin', { GOOS: 'darwin', GOARCH: 'arm64' }],
  ['x86_64-apple-darwin', { GOOS: 'darwin', GOARCH: 'amd64' }],
  ['aarch64-unknown-linux-gnu', { GOOS: 'linux', GOARCH: 'arm64' }],
  ['x86_64-unknown-linux-gnu', { GOOS: 'linux', GOARCH: 'amd64' }],
  ['aarch64-pc-windows-msvc', { GOOS: 'windows', GOARCH: 'arm64' }],
  ['x86_64-pc-windows-msvc', { GOOS: 'windows', GOARCH: 'amd64' }],
]);

const systems = { darwin: 'apple-darwin', linux: 'unknown-linux-gnu', win32: 'pc-windows-msvc' };
const processors = { arm64: 'aarch64', x64: 'x86_64' };

export function targetTriple({ environment, platform, arch }) {
  return environment.TAURI_ENV_TARGET_TRIPLE ?? `${processors[arch]}-${systems[platform]}`;
}

export function isForMac(triple) {
  return targets.get(triple)?.GOOS === 'darwin';
}

function olderVersions(montereyModule) {
  const version = /^go (\S+)$/m.exec(montereyModule)?.[1];
  if (!version) throw new Error('monterey/go.mod names no version of Go');
  return { module: ['-modfile=monterey/go.mod'], toolchain: { GOTOOLCHAIN: `go${version}` } };
}

const versionPackage = 'github.com/xicko/tsynapse/server/internal/version';
const releasePattern = /^[0-9A-Za-z][0-9A-Za-z._-]{0,99}$/;

export function releaseOf(environment, commitName) {
  const release = environment.TSYN_RELEASE || commitName();
  if (release === undefined) return undefined;
  if (!releasePattern.test(release)) throw new Error(`${release} cannot be a version`);
  const builtAt = environment.TSYN_BUILT_AT;
  return { name: release, builtAt: /^[1-9]\d*$/.test(builtAt) ? builtAt : undefined };
}

function settingsOf(release) {
  if (!release?.builtAt) return '-s -w';
  const { name, builtAt } = release;
  return `-s -w -X ${versionPackage}.release=${name} -X ${versionPackage}.builtAt=${builtAt}`;
}

export function nodeBuild(triple, binaries, montereyModule, release) {
  const go = targets.get(triple);
  if (!go) {
    throw new Error(`tsyn cannot be built for ${triple}. Known: ${[...targets.keys()].join(', ')}`);
  }
  const extension = go.GOOS === 'windows' ? '.exe' : '';
  const output = join(binaries, `tsyn-${triple}${extension}`);
  const { module, toolchain } = isForMac(triple)
    ? olderVersions(montereyModule)
    : { module: [], toolchain: {} };
  return {
    output,
    environment: { ...go, ...toolchain, CGO_ENABLED: '0' },
    arguments: [
      ...['build', ...module, '-tags=nohub', '-trimpath', `-ldflags=${settingsOf(release)}`],
      ...['-o', output, './cmd/tsyn'],
    ],
  };
}

export function finishedPrograms({ target, triple, debug, builtAt }) {
  const mode = debug ? 'debug' : 'release';
  const folders = [join(target, triple, mode), join(target, mode)]
    .map((folder) => ({ folder, at: builtAt(join(folder, 'tsynapse')) }))
    .filter(({ at }) => at > 0)
    .sort((one, other) => other.at - one.at);
  if (folders.length === 0) throw new Error(`no finished app for ${triple} in ${target}`);
  return [join(folders[0].folder, 'tsynapse'), join(folders[0].folder, 'tsyn')];
}
