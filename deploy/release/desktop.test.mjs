import assert from 'node:assert/strict';
import { mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { desktopKey, desktopSettings, desktopTargets, findPackage } from './desktop.mjs';
import { run } from './run.mjs';

function folderFor(t) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-desktop-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  return folder;
}

const triples = (targets) => targets.map(({ triple }) => triple);

test('a Mac builds the app for both kinds of Mac, and says what it lacks', () => {
  const mac = { system: 'darwin', cpu: 'arm64' };
  const both = desktopTargets({ ...mac, isInstalled: () => true });
  assert.deepEqual(triples(both.ready), ['aarch64-apple-darwin', 'x86_64-apple-darwin']);
  const one = desktopTargets({ ...mac, isInstalled: (triple) => triple.startsWith('aarch64') });
  assert.deepEqual(triples(one.ready), ['aarch64-apple-darwin']);
  assert.deepEqual(one.missing, ['x86_64-apple-darwin']);
  const linux = desktopTargets({ system: 'linux', cpu: 'x64', isInstalled: () => true });
  assert.deepEqual(triples(linux.ready), ['x86_64-unknown-linux-gnu']);
  assert.throws(() => desktopTargets({ system: 'win32', cpu: 'x64' }), /macOS or Linux/);
});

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
