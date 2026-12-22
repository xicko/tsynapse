import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const names = (text, pattern) => [...text.matchAll(pattern)].map(([, name]) => name).sort();

const capability = JSON.parse(read('../src-tauri/capabilities/main.json'));
const { app } = JSON.parse(read('../src-tauri/tauri.conf.json'));
const isFromPlugin = (permission) => permission.includes(':');
const allowed = capability.permissions
  .filter((permission) => !isFromPlugin(permission))
  .map((permission) => permission.replace(/^allow-/, '').replaceAll('-', '_'))
  .sort();

test('the page may call the commands that it uses, and no others', () => {
  const [, declared] = /COMMANDS[^=]*= &\[(.*?)\]/s.exec(read('../src-tauri/build.rs'));
  const used = names(read('../../mobile/src/desktop/shell.web.ts'), /call(?:<[^>]*>)?\('(\w+)'/g);
  const handled = names(read('../src-tauri/src/lib.rs'), /commands::(\w+),/g);
  assert.deepEqual(used, allowed);
  assert.deepEqual(names(declared, /"(\w+)"/g), allowed);
  assert.deepEqual(handled, allowed);
});

test('the only thing a plugin tells the page is what its own script asks at the start', () => {
  assert.deepEqual(capability.permissions.filter(isFromPlugin), [
    'notification:allow-is-permission-granted',
  ]);
});

test('only the page of the app may call them', () => {
  assert.deepEqual(app.security.capabilities, [capability.identifier]);
  assert.deepEqual(capability.windows, ['main']);
  assert.equal(capability.remote, undefined);
  assert.equal(capability.local ?? true, true);
  assert.equal(app.withGlobalTauri ?? false, false);
});

test('the page runs only its own scripts', () => {
  const { csp } = app.security;
  assert.equal(csp['default-src'], "'none'");
  assert.equal(csp['script-src'], "'self'");
  assert.deepEqual(app.security.dangerousDisableAssetCspModification, ['style-src']);
});
