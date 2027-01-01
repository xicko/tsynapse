import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { test } from 'node:test';

const read = (path) => readFile(new URL(`../apps/mobile/${path}`, import.meta.url), 'utf8');

test('the app can never ask Android where the phone is', async () => {
  const { expo } = JSON.parse(await read('app.json'));
  const manifest = await read('modules/tsynapse-native/android/src/main/AndroidManifest.xml');
  for (const permission of ['ACCESS_COARSE_LOCATION', 'ACCESS_FINE_LOCATION']) {
    assert.ok(expo.android.blockedPermissions.includes(`android.permission.${permission}`));
    assert.ok(!manifest.includes(permission));
  }
});
