import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { nodeBuild, targetTriple } from './targets.mjs';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('the target of the running Tauri build comes before the computer it runs on', () => {
  const mac = { platform: 'darwin', arch: 'arm64' };
  assert.equal(targetTriple({ environment: {}, ...mac }), 'aarch64-apple-darwin');
  assert.equal(
    targetTriple({ environment: { TAURI_ENV_TARGET_TRIPLE: 'x86_64-apple-darwin' }, ...mac }),
    'x86_64-apple-darwin',
  );
  assert.equal(
    targetTriple({ environment: {}, platform: 'win32', arch: 'x64' }),
    'x86_64-pc-windows-msvc',
  );
});

test('the binary has the name that Tauri looks for', () => {
  const windows = nodeBuild('x86_64-pc-windows-msvc', 'binaries');
  assert.deepEqual(windows.environment, { GOOS: 'windows', GOARCH: 'amd64', CGO_ENABLED: '0' });
  assert.ok(windows.arguments.includes(join('binaries', 'tsyn-x86_64-pc-windows-msvc.exe')));
  const linux = nodeBuild('aarch64-unknown-linux-gnu', 'binaries');
  assert.ok(linux.arguments.includes(join('binaries', 'tsyn-aarch64-unknown-linux-gnu')));
});

test('a target without a Go build stops with its name', () => {
  assert.throws(() => nodeBuild('universal-apple-darwin', 'binaries'), /universal-apple-darwin/);
  assert.throws(() => nodeBuild('undefined-undefined', 'binaries'), /undefined-undefined/);
});

test('the bundle asks for the binary that is built here', () => {
  const { bundle } = JSON.parse(read('../src-tauri/tauri.conf.json'));
  assert.deepEqual(bundle.externalBin, ['binaries/tsyn']);
});

test('the app, the crate and the package have one version', () => {
  const { version } = JSON.parse(read('../package.json'));
  assert.equal(JSON.parse(read('../src-tauri/tauri.conf.json')).version, '../package.json');
  assert.match(read('../src-tauri/Cargo.toml'), new RegExp(`^version = "${version}"$`, 'm'));
});
