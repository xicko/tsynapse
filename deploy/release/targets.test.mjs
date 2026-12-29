import assert from 'node:assert/strict';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { planMacApp, summaryOf } from './apps.mjs';
import { desktopTargets, languageOf, microsoftFiles, missingWebView } from './targets.mjs';

const triples = (targets) => targets.map(({ triple }) => triple);

const macs = ['aarch64-apple-darwin', 'x86_64-apple-darwin'];
const windows = 'x86_64-pc-windows-msvc';
const linux = 'x86_64-unknown-linux-gnu';
const everything = {
  isInstalled: () => true,
  isThere: () => true,
  hasLibrary: () => true,
  hasMicrosoftFiles: () => true,
};
const onMac = { system: 'darwin', cpu: 'arm64', ...everything };
const onLinux = { system: 'linux', cpu: 'x64', ...everything };

test('a Mac builds the app for both kinds of Mac and for Windows', () => {
  assert.deepEqual(triples(desktopTargets(onMac).ready), [...macs, windows]);
  const one = desktopTargets({ ...onMac, isInstalled: (triple) => triple.startsWith('aarch64') });
  assert.deepEqual(triples(one.ready), ['aarch64-apple-darwin']);
  assert.deepEqual(
    one.missing.map(({ command }) => command),
    ['rustup target add x86_64-apple-darwin', `rustup target add ${windows}`],
  );
  assert.throws(() => desktopTargets({ system: 'win32', cpu: 'x64' }), /macOS or Linux/);
});

test('a Linux computer builds the app for Windows and for itself, and none for a Mac', () => {
  const { ready, missing, buildsForMacs } = desktopTargets(onLinux);
  assert.deepEqual([triples(ready), missing, buildsForMacs], [[windows, linux], [], false]);
  assert.equal(desktopTargets(onMac).buildsForMacs, true);
  const arm = desktopTargets({ ...onLinux, cpu: 'arm64' });
  assert.deepEqual(triples(arm.ready), [windows, 'aarch64-unknown-linux-gnu']);
});

test('a computer without a tool says how to get it, in the words of its system', () => {
  const lackOf = (computer, known) => {
    const { missing } = desktopTargets({ ...computer, ...known });
    return missing.map(({ triple, command }) => `${triple}: ${command}`).join();
  };
  const without = (tool) => ({ isThere: (name) => name !== tool });
  for (const tool of ['makensis', 'lld-link', 'llvm-rc', 'clang-cl']) {
    assert.equal(lackOf(onMac, without(tool)), `${windows}: brew install llvm lld makensis`);
  }
  for (const tool of ['makensis', 'lld-link', 'llvm-rc', 'clang']) {
    assert.equal(
      lackOf(onLinux, without(tool)),
      `${windows}: sudo apt install clang lld llvm nsis`,
    );
  }
  assert.equal(lackOf(onLinux, without('clang-cl')), '');
  for (const computer of [onMac, onLinux]) {
    const runner = `${windows}: cargo install --locked cargo-xwin`;
    assert.equal(lackOf(computer, without('cargo-xwin')), runner);
    const files = lackOf(computer, { hasMicrosoftFiles: () => false });
    assert.equal(files, `${windows}: cargo xwin cache xwin`);
  }
  assert.match(
    lackOf(onLinux, { hasLibrary: () => false }),
    new RegExp(`^${linux}: sudo apt install .*libwebkit2gtk-4\\.1-dev`),
  );
});

test('the files of Microsoft are looked for where cargo-xwin puts them', () => {
  const home = '/home/me';
  const place = (system, environment = {}) => microsoftFiles({ system, home, environment });
  assert.equal(place('darwin'), '/home/me/Library/Caches/cargo-xwin/xwin/DONE');
  assert.equal(place('linux'), '/home/me/.cache/cargo-xwin/xwin/DONE');
  assert.equal(place('linux', { XDG_CACHE_HOME: '/cache' }), '/cache/cargo-xwin/xwin/DONE');
  assert.equal(place('linux', { XWIN_CACHE_DIR: '/files' }), '/files/xwin/DONE');
});

test('a build without a language gets one, and a chosen one stays', () => {
  assert.deepEqual(languageOf({}, 'linux'), { LANG: 'C.UTF-8' });
  assert.deepEqual(languageOf({ LANG: '' }, 'darwin'), { LANG: 'en_US.UTF-8' });
  assert.deepEqual(languageOf({ LC_ALL: 'de_DE.UTF-8' }, 'linux'), {});
});

test('the app for Macs alone is built on a Mac, and without the other apps', async (t) => {
  const own = mkdtempSync(join(tmpdir(), 'tsynapse-macos-'));
  t.after(() => rmSync(own, { recursive: true, force: true }));
  const planOn = (computer) => planMacApp({ own, targets: desktopTargets(computer) });
  await assert.rejects(planOn(onLinux), /only be built on a Mac/);
  await assert.rejects(planMacApp({ own, unsigned: true, targets: {} }), /needs the keys/);
  await assert.rejects(planOn({ ...onMac, isInstalled: () => false }), /rustup target add/);
  const plan = await planOn(onMac);
  assert.deepEqual(triples(plan.desktop.targets), macs);
  assert.equal(plan.android.sdk, undefined);
  assert.doesNotMatch(summaryOf(plan), /Android|windows/);
});

test('a Linux without the web view hears which packages it needs', () => {
  const lacks = (name) => name !== 'webkit2gtk-4.1';
  assert.match(missingWebView('linux', lacks), /Run: sudo apt install .*libwebkit2gtk-4\.1-dev/);
  assert.equal(
    missingWebView('linux', () => true),
    undefined,
  );
  assert.equal(missingWebView('darwin', lacks), undefined);
});
