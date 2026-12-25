import assert from 'node:assert/strict';
import { dirname } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { getConfig } from 'expo/config';

const app = dirname(dirname(fileURLToPath(import.meta.url)));
const { android, plugins } = getConfig(app).exp;

test('the app may use the microphone, and nothing else for sound', () => {
  assert.ok(android.permissions.includes('android.permission.RECORD_AUDIO'));
  assert.ok(!android.blockedPermissions.includes('android.permission.RECORD_AUDIO'));
  assert.ok(android.blockedPermissions.includes('android.permission.MODIFY_AUDIO_SETTINGS'));
  const names = plugins.map((plugin) => (Array.isArray(plugin) ? plugin[0] : plugin));
  assert.ok(!names.includes('expo-audio') && !names.includes('expo-speech-recognition'));
});

test('the app does not ask to draw over other apps', () => {
  assert.ok(android.blockedPermissions.includes('android.permission.SYSTEM_ALERT_WINDOW'));
});
