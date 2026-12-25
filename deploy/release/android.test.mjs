import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import {
  chmodSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { androidKey, checkAndroidTools, checkApk, findBuildTool, findSdk } from './android.mjs';
import { planApps, summaryOf } from './apps.mjs';
import { desktopVersion, minutesSince2026 } from './versions.mjs';

const hasJava = spawnSync('keytool', ['-help']).status === 0;
const certificate = 'c'.repeat(64);

function folderFor(t) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-android-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  return folder;
}

function writeProgram(path, answer) {
  writeFileSync(path, `#!/bin/sh\ncat <<'END'\n${answer}\nEND\n`);
  chmodSync(path, 0o755);
}

function sdkThatSays(t, { signers, badging }) {
  const sdk = folderFor(t);
  const tools = join(sdk, 'build-tools', '36.0.0');
  mkdirSync(tools, { recursive: true });
  writeProgram(join(tools, 'apksigner'), signers);
  writeProgram(join(tools, 'aapt2'), badging);
  return sdk;
}

test('the numbers of the apps grow with every minute', () => {
  const at = Date.UTC(2026, 11, 24, 12, 34, 56) / 1000;
  assert.equal(minutesSince2026(at), 357 * 24 * 60 + 12 * 60 + 34);
  assert.equal(desktopVersion(at), '1.357.754');
  assert.equal(minutesSince2026(at + 60), minutesSince2026(at) + 1);
  assert.throws(() => minutesSince2026(0), /clock/);
});

test('the Android SDK is found where it is named or where it usually is', (t) => {
  const home = folderFor(t);
  assert.equal(findSdk({}, home), undefined);
  const usual = join(home, 'Library', 'Android', 'sdk');
  mkdirSync(join(usual, 'platforms'), { recursive: true });
  assert.equal(findSdk({}, home), usual);
  const named = join(home, 'named');
  assert.equal(findSdk({ ANDROID_HOME: named }, home), usual);
  mkdirSync(join(named, 'platforms'), { recursive: true });
  assert.equal(findSdk({ ANDROID_HOME: named }, home), named);
});

test('the newest build tools check the app', async (t) => {
  const sdk = folderFor(t);
  await assert.rejects(findBuildTool(sdk, 'aapt2'), /has no aapt2/);
  for (const version of ['9.0.0', '36.0.0', '36.1.0', '37.0.0-rc1']) {
    mkdirSync(join(sdk, 'build-tools', version), { recursive: true });
    writeFileSync(join(sdk, 'build-tools', version, 'aapt2'), '');
  }
  assert.equal(await findBuildTool(sdk, 'aapt2'), join(sdk, 'build-tools', '36.1.0', 'aapt2'));
});

test('a build of the Android app that would fail at the end does not begin', async (t) => {
  const sdk = sdkThatSays(t, { signers: '', badging: '' });
  const javaThatSays = (text) => {
    const path = join(folderFor(t), 'java');
    writeFileSync(path, `#!/bin/sh\necho '${text}' >&2\n`, { mode: 0o755 });
    return path;
  };
  await checkAndroidTools(sdk, javaThatSays('openjdk version "17.0.10" 2026-01-20'));
  await checkAndroidTools(sdk, javaThatSays('openjdk version "21" 2025-09-16'));
  const old = javaThatSays('java version "1.8.0_401"');
  await assert.rejects(checkAndroidTools(sdk, old), /Java 17 or newer, and this is Java 1\./);
  await assert.rejects(checkAndroidTools(sdk, '/no/java'), /there is no Java here/);
  await assert.rejects(checkAndroidTools(folderFor(t), old), /has no apksigner/);
});

test(
  'the key of the Android app is made once and nobody else can read it',
  { skip: hasJava ? false : 'there is no Java here' },
  async (t) => {
    const folder = folderFor(t);
    const first = await androidKey(folder);
    assert.equal(first.isNew, true);
    assert.match(first.certificate, /^[0-9a-f]{64}$/);
    const secrets = [join(folder, 'android.keystore'), join(folder, 'android-password')];
    for (const path of secrets) assert.equal(statSync(path).mode & 0o777, 0o600);
    const password = readFileSync(secrets[1], 'utf8').trim();
    assert.ok(password.length >= 40);
    const again = await androidKey(folder);
    assert.deepEqual(again, { ...first, isNew: false });
    chmodSync(secrets[0], 0o644);
    await assert.rejects(androidKey(folder), /other users of this computer may read/);
    chmodSync(secrets[0], 0o600);
    rmSync(secrets[1]);
    await assert.rejects(androidKey(folder), /android-password is missing/);
  },
);

test('an app with the debug key never gets into a release', async (t) => {
  const signers = (digest) =>
    `Signer #1 certificate DN: CN=x\nSigner #1 certificate SHA-256 digest: ${digest}`;
  const badging = `package: name='com.xicko.tsynapse' versionCode='514834' versionName='1.2.3' platformBuildVersionName='16'\nsdkVersion:'24'`;
  const wanted = { versionCode: 514834, version: '1.2.3', certificate };
  const check = (answers, changes) =>
    checkApk('app.apk', { ...wanted, ...changes, sdk: sdkThatSays(t, answers) });
  await check({ signers: signers(certificate), badging });
  const debug = `${signers(certificate)}\n${signers('d'.repeat(64))}`;
  for (const text of [signers('d'.repeat(64)), debug, 'DOES NOT VERIFY']) {
    await assert.rejects(check({ signers: text, badging }), /signed with another key/);
  }
  const right = signers(certificate);
  await assert.rejects(check({ signers: right, badging }, { versionCode: 1 }), /describes itself/);
  const stranger = badging.replace('com.xicko.tsynapse', 'org.example');
  await assert.rejects(check({ signers: right, badging: stranger }), /describes itself/);
});

test('a release without keys has no apps, and the summary says why', async (t) => {
  const own = folderFor(t);
  const unsigned = await planApps({ own, unsigned: true });
  assert.match(summaryOf(unsigned), /Android app: left out, an unsigned.*\nDesktop app: left out/);
  await assert.rejects(planApps({ own, unsigned: true, desktop: true }), /signed release/);
  const chosen = await planApps({ own, withoutAndroid: true });
  assert.match(summaryOf(chosen), /Android app: left out, as you asked\n.*--desktop adds it/);
  assert.equal(unsigned.android.sdk ?? chosen.android.sdk, undefined);
});
