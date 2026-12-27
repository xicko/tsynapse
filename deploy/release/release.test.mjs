import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir, userInfo } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { brotliDecompressSync, gunzipSync } from 'node:zlib';

import {
  archiveOptions,
  nameWebPage,
  packPrograms,
  packWeb,
  writeChecksums,
  writeManifest,
} from './contents.mjs';
import { minimumMacOSOf } from './macos.mjs';
import { checkVersion, goBuild, goVersionOf, programs } from './programs.mjs';

const server = fileURLToPath(new URL('../../server', import.meta.url));

function folderFor(t) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-release-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  return folder;
}

function macProgram(command, value) {
  const other = Buffer.alloc(24);
  other.writeUInt32LE(0x1b, 0);
  other.writeUInt32LE(other.length, 4);
  const load = Buffer.alloc(24);
  load.writeUInt32LE(command, 0);
  load.writeUInt32LE(load.length, 4);
  load.writeUInt32LE(value, command === 0x32 ? 12 : 8);
  const header = Buffer.alloc(32);
  header.writeUInt32LE(0xfeedfacf, 0);
  header.writeUInt32LE(2, 16);
  return Buffer.concat([header, other, load]);
}

test('a release has a program for every computer, also for macOS 12', () => {
  const names = programs.map(({ name }) => name);
  assert.equal(new Set(names).size, names.length);
  for (const [os, end] of [
    ['linux', ''],
    ['darwin', ''],
    ['darwin', '-macos12'],
    ['windows', '.exe'],
  ]) {
    for (const arch of ['amd64', 'arm64']) assert.ok(names.includes(`tsyn-${os}-${arch}${end}`));
  }
});

test('the program for macOS 12 is built with modules and a Go of its own', async () => {
  const old = programs.find(({ name }) => name === 'tsyn-darwin-amd64-macos12');
  const { command, environment } = await goBuild({
    program: old,
    version: '1.2.3',
    builtAt: 1766534400,
    server,
    folder: '/out',
  });
  assert.ok(command.includes('-modfile=monterey/go.mod'));
  assert.match(environment.GOTOOLCHAIN, /^go1\.26\./);
  assert.equal(environment.GOARCH, 'amd64');
  const present = programs.find(({ name }) => name === 'tsyn-darwin-amd64');
  const wanted = { program: present, version: '1.2.3', server, folder: '/out' };
  const build = await goBuild({ ...wanted, builtAt: 1766534400 });
  assert.equal(build.environment.GOTOOLCHAIN, undefined);
  const settings = build.command.find((word) => word.startsWith('-ldflags='));
  assert.match(settings, /version\.release=1\.2\.3 -X \S+version\.builtAt=1766534400$/);
  await assert.rejects(goBuild(wanted), /needs its time/);
});

test('the modules for macOS 12 have the same source as the others', async () => {
  const requiredBy = (path) =>
    [...readFileSync(join(server, path), 'utf8').matchAll(/^\t(\S+) v\S+$/gm)].map(
      ([, name]) => name,
    );
  assert.deepEqual(requiredBy('monterey/go.mod'), requiredBy('go.mod'));
  await assert.rejects(goVersionOf(join(server, 'monterey', 'go.sum')), /names no version of Go/);
});

test('the oldest macOS is read from the program itself', () => {
  assert.equal(minimumMacOSOf(macProgram(0x32, 0x000c0000)), '12.0');
  assert.equal(minimumMacOSOf(macProgram(0x24, 0x000d0300)), '13.3');
  assert.throws(() => minimumMacOSOf(macProgram(0x19, 0)), /does not name the macOS/);
  assert.throws(() => minimumMacOSOf(Buffer.from('MZ')), /not a program for macOS/);
});

test('a program for macOS 12 that needs a newer one stops the release', async (t) => {
  const folder = folderFor(t);
  const program = { name: 'tsyn-darwin-arm64-macos12', os: 'darwin', arch: 'arm64' };
  const content = macProgram(0x32, 0x000d0000);
  writeFileSync(join(folder, program.name), content);
  await assert.rejects(
    writeManifest({ folder, version: '1', programs: [{ ...program, minimumSystem: '12.0' }] }),
    /needs macOS 13\.0, not 12\.0/,
  );
  await writeManifest({ folder, version: '1', programs: [program] });
  assert.deepEqual(JSON.parse(readFileSync(join(folder, 'programs.json'), 'utf8')), {
    version: '1',
    programs: [
      {
        ...program,
        minimumSystem: '13.0',
        sizeBytes: content.length,
        sha256: createHash('sha256').update(content).digest('hex'),
      },
    ],
  });
});

test('the web page carries the name of its release', async (t) => {
  const folder = folderFor(t);
  const page = join(folder, 'index.html');
  writeFileSync(page, '<head><title>app</title></head><body></body>');
  await nameWebPage(folder, '2026-12-22-0123456789ab');
  assert.equal(
    readFileSync(page, 'utf8'),
    '<head><title>app</title><meta name="release" content="2026-12-22-0123456789ab">\n</head><body></body>',
  );
  await assert.rejects(nameWebPage(folder, '"><script>'), /cannot be a version/);
  writeFileSync(page, 'no page');
  await assert.rejects(nameWebPage(folder, '1'), /no head/);
});

test('the web files that shrink lie packed beside themselves', async (t) => {
  const folder = folderFor(t);
  const scripts = join(folder, '_expo', 'static');
  mkdirSync(scripts, { recursive: true });
  const content = 'a long script '.repeat(1000);
  for (const name of ['index.html', '_expo/static/[id]-1.js', 'photo.png']) {
    writeFileSync(join(folder, name), content);
  }
  writeFileSync(join(folder, 'short.json'), '{}');
  await packWeb(folder);
  assert.deepEqual(readdirSync(scripts).sort(), ['[id]-1.js', '[id]-1.js.br', '[id]-1.js.gz']);
  assert.deepEqual(
    readdirSync(folder).sort(),
    ['_expo', 'index.html', 'index.html.br', 'index.html.gz', 'photo.png', 'short.json'].sort(),
  );
  for (const [suffix, unpack] of [
    ['.br', brotliDecompressSync],
    ['.gz', gunzipSync],
  ]) {
    const packed = readFileSync(join(folder, `index.html${suffix}`));
    assert.ok(packed.length < content.length / 10);
    assert.equal(unpack(packed).toString(), content);
  }
});

test('the checksums cover every file and notice a change', async (t) => {
  const folder = folderFor(t);
  mkdirSync(join(folder, 'web', '(hub)'), { recursive: true });
  for (const name of ['hub.sh', 'web/a file.js', 'web/(hub)/index.html']) {
    writeFileSync(join(folder, name), name);
  }
  await writeChecksums(folder);
  await writeChecksums(folder);
  const check = () =>
    spawnSync(
      '/bin/sh',
      [
        '-c',
        'if command -v sha256sum; then sha256sum -c SHA256SUMS; else shasum -a 256 -c SHA256SUMS; fi',
      ],
      {
        cwd: folder,
        encoding: 'utf8',
      },
    );
  const { status, stdout } = check();
  assert.equal(status, 0);
  assert.equal(stdout.match(/: OK$/gm).length, 3);
  writeFileSync(join(folder, 'web', 'a file.js'), 'changed');
  assert.notEqual(check().status, 0);
});

test('programs and the Android app are packed, and the list goes on naming them whole', async (t) => {
  const folder = folderFor(t);
  const app = { name: 'tsynapse-android-arm64.apk', os: 'android', arch: 'arm64' };
  const program = { name: 'tsyn-linux-arm64', os: 'linux', arch: 'arm64' };
  const alreadyPacked = ['tsynapse-darwin-arm64.app.tar.gz', 'tsynapse-linux-amd64.deb'];
  const content = 'a program '.repeat(1000);
  for (const name of [app.name, program.name, ...alreadyPacked]) {
    writeFileSync(join(folder, name), content);
  }
  await writeManifest({ folder, version: '1', programs: [program] });
  await packPrograms(folder);
  assert.deepEqual(
    readdirSync(folder).sort(),
    ['programs.json', `${program.name}.gz`, `${app.name}.gz`, ...alreadyPacked].sort(),
  );
  const packed = readFileSync(join(folder, `${program.name}.gz`));
  assert.ok(packed.length < content.length / 10);
  assert.equal(gunzipSync(packed).toString(), content);
  const [listed] = JSON.parse(readFileSync(join(folder, 'programs.json'), 'utf8')).programs;
  assert.deepEqual([listed.name, listed.sizeBytes], [program.name, content.length]);
});

test('an archive does not say who built it', (t) => {
  const folder = folderFor(t);
  writeFileSync(join(folder, 'file'), '');
  const archive = join(folder, 'archive.tar');
  const description = spawnSync('tar', ['--version'], { encoding: 'utf8' }).stdout;
  const made = spawnSync(
    'tar',
    [...archiveOptions(description), '-cf', archive, '-C', folder, 'file'],
    {
      encoding: 'utf8',
    },
  );
  assert.equal(made.status, 0, made.stderr);
  assert.ok(existsSync(archive));
  assert.ok(!readFileSync(archive, 'latin1').includes(userInfo().username));
});

test('a version is safe in a file name, a tag and a script', () => {
  for (const version of ['2026-12-23-0123456789ab', '1.2.3'])
    assert.equal(checkVersion(version), version);
  for (const version of ['', '../x', 'a b', '-v', '1+2', '1;rm', '$(id)']) {
    assert.throws(() => checkVersion(version), /cannot be a version/);
  }
});
