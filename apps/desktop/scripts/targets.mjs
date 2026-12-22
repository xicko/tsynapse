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

export function nodeBuild(triple, binaries) {
  const go = targets.get(triple);
  if (!go) {
    throw new Error(`tsyn cannot be built for ${triple}. Known: ${[...targets.keys()].join(', ')}`);
  }
  const extension = go.GOOS === 'windows' ? '.exe' : '';
  const output = join(binaries, `tsyn-${triple}${extension}`);
  return {
    environment: { ...go, CGO_ENABLED: '0' },
    arguments: ['build', '-trimpath', '-ldflags=-s -w', '-o', output, './cmd/tsyn'],
  };
}
