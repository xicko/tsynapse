import assert from 'node:assert/strict';
import { createPublicKey, generateKeyPairSync, verify } from 'node:crypto';
import {
  chmodSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  statSync,
  symlinkSync,
  writeFileSync,
} from 'node:fs';
import { homedir, tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { writeManifest } from './contents.mjs';
import { adviceOn, ownFolder, prepareOwnFolder, signingKey } from './signing.mjs';

const repository = fileURLToPath(new URL('../..', import.meta.url));
const purpose = 'tsynapse release 1\n';

function folderFor(t) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-signing-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  return folder;
}

test('the key is made once, for nobody else to read, and never shown', async (t) => {
  const folder = await prepareOwnFolder(join(folderFor(t), 'own'), repository);
  assert.equal(statSync(folder).mode & 0o777, 0o700);
  const first = await signingKey(folder);
  assert.equal(first.isNew, true);
  assert.equal(statSync(first.path).mode & 0o777, 0o600);
  const secret = readFileSync(first.path, 'utf8');
  const advice = adviceOn(folder);
  assert.ok(advice.includes(folder) && advice.includes('in a safe place'));
  assert.ok(!secret.split('\n').some((line) => line !== '' && advice.includes(line)));

  const again = await signingKey(folder);
  assert.equal(again.isNew, false);
  assert.equal(again.publicKey, first.publicKey);
  assert.equal(Buffer.from(first.publicKey, 'base64').length, 32);
  assert.equal(readFileSync(first.path, 'utf8'), secret);
});

test('a key that others can read, or that is none, stops the release', async (t) => {
  const folder = folderFor(t);
  const { path } = await signingKey(folder);
  chmodSync(path, 0o640);
  await assert.rejects(signingKey(folder), /other users of this computer may read .* chmod 600/);
  chmodSync(path, 0o600);
  writeFileSync(path, 'not a key');
  await assert.rejects(signingKey(folder), /holds no key/);
  const { privateKey } = generateKeyPairSync('x25519');
  writeFileSync(path, privateKey.export({ type: 'pkcs8', format: 'pem' }));
  await assert.rejects(signingKey(folder), /another kind of key/);
});

test('the key never lands in the repository', async (t) => {
  assert.equal(ownFolder({}), join(homedir(), '.tsynapse-release'));
  assert.equal(ownFolder({ TSYN_RELEASE_DIR: '/some/where' }), '/some/where');
  const folder = folderFor(t);
  const checkout = join(folder, 'checkout');
  mkdirSync(checkout);
  symlinkSync(checkout, join(folder, 'elsewhere'));
  for (const place of [checkout, join(checkout, 'deploy'), join(folder, 'elsewhere', 'own')]) {
    await assert.rejects(prepareOwnFolder(place, checkout), /must stay outside the repository/);
  }
  await prepareOwnFolder(join(folder, 'checkout-keys'), checkout);
});

test('the signature covers the release, its time and every program', async (t) => {
  const folder = folderFor(t);
  const signer = await signingKey(folder);
  writeFileSync(join(folder, 'tsyn-linux-arm64'), 'a program');
  const programs = [{ name: 'tsyn-linux-arm64', os: 'linux', arch: 'arm64' }];
  await writeManifest({ folder, version: '1.2.3', builtAt: 1766534400, programs, signer });
  const manifest = JSON.parse(readFileSync(join(folder, 'programs.json'), 'utf8'));
  assert.deepEqual(JSON.parse(manifest.statement), {
    version: '1.2.3',
    builtAt: 1766534400,
    programs: manifest.programs,
  });
  assert.equal(manifest.publicKey, signer.publicKey);
  const key = createPublicKey({
    key: {
      kty: 'OKP',
      crv: 'Ed25519',
      x: Buffer.from(manifest.publicKey, 'base64').toString('base64url'),
    },
    format: 'jwk',
  });
  const isSigned = (text) =>
    verify(null, Buffer.from(purpose + text), key, Buffer.from(manifest.signature, 'base64'));
  assert.ok(isSigned(manifest.statement));
  assert.ok(!isSigned(manifest.statement.replace('1766534400', '1766534401')));
});

test('the signature covers the apps, and an unsigned release has none', async (t) => {
  const folder = folderFor(t);
  const signer = await signingKey(folder);
  writeFileSync(join(folder, 'tsynapse-android-arm64.apk'), 'an app');
  const app = { name: 'tsynapse-android-arm64.apk', os: 'android', versionCode: 514834 };
  const release = { folder, version: '1.2.3', builtAt: 1798070400, programs: [], apps: [app] };
  await writeManifest({ ...release, signer });
  const manifest = JSON.parse(readFileSync(join(folder, 'programs.json'), 'utf8'));
  assert.equal(manifest.apps[0].sizeBytes, 6);
  assert.match(manifest.apps[0].sha256, /^[0-9a-f]{64}$/);
  assert.deepEqual(JSON.parse(manifest.statement).apps, manifest.apps);
  await assert.rejects(writeManifest(release), /only to a signed release/);
});

test('a computer checks the same text that is signed here', () => {
  const checked = readFileSync(join(repository, 'server/internal/release/release.go'), 'utf8');
  assert.ok(checked.includes(`= ${JSON.stringify(purpose)}\n`));
});
