import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { finishedPrograms, isForMac, nodeBuild, releaseOf, targetTriple } from './targets.mjs';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const monterey = read('../../../server/monterey/go.mod');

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
  const windows = nodeBuild('x86_64-pc-windows-msvc', 'binaries', monterey);
  assert.deepEqual(windows.environment, { GOOS: 'windows', GOARCH: 'amd64', CGO_ENABLED: '0' });
  assert.ok(windows.arguments.includes(join('binaries', 'tsyn-x86_64-pc-windows-msvc.exe')));
  const linux = nodeBuild('aarch64-unknown-linux-gnu', 'binaries', monterey);
  assert.ok(linux.arguments.includes(join('binaries', 'tsyn-aarch64-unknown-linux-gnu')));
});

test('the node of a Mac is built with the versions that still run on macOS 12', () => {
  for (const triple of ['aarch64-apple-darwin', 'x86_64-apple-darwin']) {
    const mac = nodeBuild(triple, 'binaries', 'module example.com/tsyn\n\ngo 1.26.12\n');
    assert.equal(mac.environment.GOTOOLCHAIN, 'go1.26.12');
    assert.ok(mac.arguments.includes('-modfile=monterey/go.mod'));
    assert.equal(mac.output, join('binaries', `tsyn-${triple}`));
  }
  assert.throws(() => nodeBuild('aarch64-apple-darwin', 'binaries', ''), /monterey\/go\.mod/);
  const linux = nodeBuild('x86_64-unknown-linux-gnu', 'binaries', monterey);
  assert.equal(linux.environment.GOTOOLCHAIN, undefined);
  assert.ok(!linux.arguments.includes('-modfile=monterey/go.mod'));
});

test('the app carries no hub', () => {
  for (const system of ['apple-darwin', 'unknown-linux-gnu', 'pc-windows-msvc']) {
    const build = nodeBuild(`aarch64-${system}`, 'binaries', monterey);
    assert.ok(build.arguments.includes('-tags=nohub'));
  }
});

test('the app and its node name the same oldest macOS', () => {
  const { bundle, build } = JSON.parse(read('../src-tauri/tauri.conf.json'));
  assert.equal(bundle.macOS.minimumSystemVersion, '12.0');
  assert.match(read('../../../server/Makefile'), /^MONTEREY_SYSTEM \??:?= 12\.0$/m);
  assert.equal(build.beforeBundleCommand, 'pnpm run minimum:check');
});

test('the check looks at the programs that were just built', () => {
  const find = (files, triple = 'x86_64-apple-darwin', debug = false) =>
    finishedPrograms({ target: 'target', triple, debug, builtAt: (path) => files[path] ?? 0 });
  const plain = join('target', 'release');
  const crossed = join('target', 'x86_64-apple-darwin', 'release');
  const older = { [join(plain, 'tsynapse')]: 1, [join(crossed, 'tsynapse')]: 2 };
  assert.deepEqual(find(older), [join(crossed, 'tsynapse'), join(crossed, 'tsyn')]);
  assert.deepEqual(find({ ...older, [join(plain, 'tsynapse')]: 3 })[0], join(plain, 'tsynapse'));
  assert.throws(() => find(older, 'x86_64-apple-darwin', true), /no finished app/);
  assert.ok(isForMac('x86_64-apple-darwin') && !isForMac('x86_64-pc-windows-msvc'));
});

test('a target without a Go build stops with its name', () => {
  assert.throws(
    () => nodeBuild('universal-apple-darwin', 'binaries', monterey),
    /universal-apple-darwin/,
  );
  assert.throws(
    () => nodeBuild('undefined-undefined', 'binaries', monterey),
    /undefined-undefined/,
  );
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

test('the app knows the release that it belongs to', () => {
  const byHand = releaseOf({}, () => '2026-12-24-0123456789ab');
  assert.deepEqual(byHand, { name: '2026-12-24-0123456789ab', builtAt: undefined });
  const environment = { TSYN_RELEASE: '1.2.3', TSYN_BUILT_AT: '1798070400' };
  const released = releaseOf(environment, () => 'another');
  assert.deepEqual(released, { name: '1.2.3', builtAt: '1798070400' });
  assert.equal(
    releaseOf({}, () => undefined),
    undefined,
  );
  assert.throws(() => releaseOf({ TSYN_RELEASE: '1 -X a.b=c' }, () => ''), /cannot be a version/);
});

test('only the node of a release calls itself one', () => {
  const settingsWith = (release) =>
    nodeBuild('x86_64-unknown-linux-gnu', 'binaries', monterey, release).arguments.find((word) =>
      word.startsWith('-ldflags='),
    );
  assert.equal(settingsWith(undefined), '-ldflags=-s -w');
  assert.equal(settingsWith({ name: '1.2.3' }), '-ldflags=-s -w');
  assert.match(
    settingsWith({ name: '1.2.3', builtAt: '1798070400' }),
    /version\.release=1\.2\.3 -X \S+version\.builtAt=1798070400$/,
  );
});
