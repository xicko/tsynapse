import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const names = (text, pattern) => [...text.matchAll(pattern)].map(([, name]) => name).sort();

const readJson = (path) => JSON.parse(read(path));
const main = readJson('../src-tauri/capabilities/main.json');
const panel = readJson('../src-tauri/capabilities/panel.json');
const { app } = readJson('../src-tauri/tauri.conf.json');
const isFromPlugin = (permission) => permission.includes(':');
const commandsOf = ({ permissions }) =>
  permissions
    .filter((permission) => !isFromPlugin(permission))
    .map((permission) => permission.replace(/^allow-/, '').replaceAll('-', '_'))
    .sort();
const allowed = [...new Set([...commandsOf(main), ...commandsOf(panel)])].sort();

test('the pages may call the commands that they use, and no others', () => {
  const [, declared] = /COMMANDS[^=]*= &\[(.*?)\]/s.exec(read('../src-tauri/build.rs'));
  const used = names(read('../../mobile/src/desktop/shell.web.ts'), /call(?:<[^>]*>)?\('(\w+)'/g);
  const [, handlers] = /generate_handler!\[(.*?)\]/s.exec(read('../src-tauri/src/lib.rs'));
  const handled = names(handlers, /\w+::(\w+)/g);
  assert.deepEqual(used, allowed);
  assert.deepEqual(names(declared, /"(\w+)"/g), allowed);
  assert.deepEqual(handled, allowed);
});

test('the only thing a plugin tells the page is what its own script asks at the start', () => {
  assert.deepEqual(main.permissions.filter(isFromPlugin), [
    'notification:allow-is-permission-granted',
  ]);
});

test('the panel can turn on nothing that reaches into the computer', () => {
  assert.deepEqual(commandsOf(panel), [
    'hide_panel',
    'ignore_next_copy',
    'open_from_panel',
    'send_kept',
    'set_clipboard',
    'take_picture',
    'take_text',
    'watch',
  ]);
  assert.deepEqual(panel.permissions.filter(isFromPlugin), []);
});

test('only the windows of the app and its panel may call them', () => {
  const pages = [main, panel];
  assert.deepEqual(app.security.capabilities, ['main', 'panel']);
  assert.deepEqual(
    pages.map(({ identifier, windows }) => [identifier, windows]),
    [
      ['main', ['main', 'session-*']],
      ['panel', ['panel']],
    ],
  );
  for (const page of pages) {
    assert.equal(page.remote, undefined);
    assert.equal(page.local ?? true, true);
  }
  assert.equal(app.withGlobalTauri ?? false, false);
});

test('the page runs only its own scripts', () => {
  const { csp } = app.security;
  assert.equal(csp['default-src'], "'none'");
  assert.equal(csp['script-src'], "'self'");
  assert.deepEqual(app.security.dangerousDisableAssetCspModification, ['style-src']);
});
