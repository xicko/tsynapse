import assert from 'node:assert/strict';
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { delimiter, join } from 'node:path';
import { test } from 'node:test';

import { buildDesktop, desktopKey, desktopSettings, findPackage } from './desktop.mjs';
import { run } from './run.mjs';
import { desktopVersion } from './versions.mjs';

function folderFor(t) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-desktop-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  return folder;
}

test('the key of the desktop app is made once and signs a version', async (t) => {
  const folder = folderFor(t);
  const first = await desktopKey(folder);
  assert.equal(first.isNew, true);
  assert.equal(statSync(join(folder, 'desktop.key')).mode & 0o777, 0o600);
  assert.match(
    Buffer.from(first.publicKey, 'base64').toString(),
    /^untrusted comment: minisign public key/,
  );
  assert.deepEqual(await desktopKey(folder), { ...first, isNew: false });

  const app = join(folder, 'app.tar.gz');
  writeFileSync(app, 'an app');
  const sign = ['--filter', '@tsynapse/desktop', 'exec', 'tauri', 'signer', 'sign'];
  run('pnpm', [...sign, '--app-version', '1.357.754', app], {
    environment: first.environment,
    read: true,
  });
  const signature = Buffer.from(readFileSync(`${app}.sig`, 'utf8'), 'base64').toString();
  assert.match(signature, /trusted comment: .*1\.357\.754/);
  rmSync(join(folder, 'desktop.key.pub'));
  await assert.rejects(desktopKey(folder), /desktop\.key\.pub is missing/);
});

test('the updater accepts only a signature that names the version', () => {
  const { version, plugins, bundle } = desktopSettings({ version: '1.2.3', publicKey: 'key' });
  assert.equal(version, '1.2.3');
  assert.equal(bundle.createUpdaterArtifacts, true);
  assert.deepEqual(plugins.updater, {
    pubkey: 'key',
    endpoints: [],
    dangerousInsecureTransportProtocol: true,
    requireSignedVersion: true,
  });
});

test('only a signed package of this version is taken', async (t) => {
  const folder = folderFor(t);
  const write = (...names) => names.forEach((name) => writeFileSync(join(folder, name), ''));
  const deb = { extension: '.deb', bundle: 'deb', version: '1.2.3' };
  write('tsynapse_1.2.2_amd64.deb', 'tsynapse_1.2.2_amd64.deb.sig');
  await assert.rejects(findPackage(folder, deb), /has no \.deb of 1\.2\.3/);
  write('tsynapse_1.2.3_amd64.deb');
  await assert.rejects(findPackage(folder, deb), /is not signed/);
  write('tsynapse_1.2.3_amd64.deb.sig');
  assert.equal(await findPackage(folder, deb), join(folder, 'tsynapse_1.2.3_amd64.deb'));
});

const standIn = `#!/bin/sh
echo "$4 $5 \${TAURI_SIGNING_PRIVATE_KEY:-without the key} $*" >>"$STAND_IN/steps"
[ "$5" = bundle ] || exit 0
mkdir -p "$STAND_IN/x86_64-pc-windows-msvc/release/bundle/nsis"
cd "$STAND_IN/x86_64-pc-windows-msvc/release/bundle/nsis"
echo setup >"tsynapse_\${VERSION}_x64-setup.exe"
echo signature >"tsynapse_\${VERSION}_x64-setup.exe.sig"
`;

test('nothing that is compiled sees the key, and it takes only the locked packages', async (t) => {
  const folder = folderFor(t);
  const builtAt = Date.UTC(2026, 11, 27) / 1000;
  writeFileSync(join(folder, 'pnpm'), standIn, { mode: 0o755 });
  const before = { ...process.env };
  t.after(() => Object.assign(process.env, before));
  Object.assign(process.env, {
    PATH: [folder, process.env.PATH].join(delimiter),
    STAND_IN: folder,
    CARGO_TARGET_DIR: folder,
    VERSION: desktopVersion(builtAt),
  });
  const given = join(folder, 'given');
  mkdirSync(given);
  const [app] = await buildDesktop({
    target: {
      triple: 'x86_64-pc-windows-msvc',
      os: 'windows',
      arch: 'amd64',
      runner: 'cargo-xwin',
    },
    key: { publicKey: 'public', environment: { TAURI_SIGNING_PRIVATE_KEY: 'with the key' } },
    version: 'v1',
    builtAt,
    folder: given,
  });
  assert.equal(app.signature, 'signature');
  assert.ok(existsSync(join(given, app.name)));
  const [build, bundle, ...more] = readFileSync(join(folder, 'steps'), 'utf8').trim().split('\n');
  assert.deepEqual(more, []);
  assert.match(
    build,
    /^tauri build without the key .* --no-bundle .* --runner cargo-xwin -- --locked$/,
  );
  assert.match(bundle, /^tauri bundle with the key .* --bundles nsis$/);
});
