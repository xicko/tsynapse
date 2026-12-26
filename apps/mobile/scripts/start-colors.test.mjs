import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

import { neutrals } from '../../../packages/ui/src/theme/palette.ts';

const read = (path) => readFileSync(new URL(`../../${path}`, import.meta.url), 'utf8');
const light = neutrals.light.page;
const dark = neutrals.dark.page;

test('the app of a phone starts in the colors of its pages', () => {
  const { expo } = JSON.parse(read('mobile/app.json'));
  const [, splash] = expo.plugins.find(([name]) => name === 'expo-splash-screen');
  assert.deepEqual(
    [splash.backgroundColor, splash.dark.backgroundColor, expo.backgroundColor],
    [light, dark, dark],
  );
  assert.deepEqual([expo.web.backgroundColor, expo.web.themeColor], [dark, dark]);
});

test('a browser shows the colors of the pages until the app is there', () => {
  const colors = read('mobile/public/index.html').matchAll(/background-color: (#\w+);/g);
  assert.deepEqual(
    [...colors].map(([, color]) => color),
    [dark, light],
  );
});

test('the windows of the desktop app open in the colors of the pages', () => {
  const { windows } = JSON.parse(read('desktop/src-tauri/tauri.conf.json')).app;
  assert.deepEqual([...new Set(windows.map(({ backgroundColor }) => backgroundColor))], [dark]);
  const code = read('desktop/src-tauri/src/window.rs');
  const inWindow = code.matchAll(/(Light|Dark|_) => Color\(0x(\w\w), 0x(\w\w), 0x(\w\w), 0xff\)/g);
  const found = Object.fromEntries(
    [...inWindow].map(([, theme, ...rgb]) => [theme, `#${rgb.join('')}`]),
  );
  assert.deepEqual([found.Light, found.Dark ?? found._], [light, dark]);
});
