import assert from 'node:assert/strict';
import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, test } from 'node:test';

import withPushMessages from './app.plugin.js';

let projectRoot;

beforeEach(async () => {
  projectRoot = await mkdtemp(join(tmpdir(), 'tsynapse-plugin-'));
});

afterEach(() => rm(projectRoot, { recursive: true }));

const addFirebaseSettings = () => writeFile(join(projectRoot, 'google-services.json'), '{}');
const configure = (android) =>
  withPushMessages({ name: 'app', android, _internal: { projectRoot } }).android;

test('leaves push off without the Firebase settings', () => {
  assert.deepEqual(configure({ package: 'org.example.app' }), { package: 'org.example.app' });
});

test('uses the Firebase settings when they are there', async () => {
  await addFirebaseSettings();
  assert.deepEqual(configure({ package: 'org.example.app' }), {
    package: 'org.example.app',
    googleServicesFile: './google-services.json',
  });
});

test('keeps settings that the app chose itself', async () => {
  await addFirebaseSettings();
  const chosen = { googleServicesFile: './other.json' };
  assert.deepEqual(configure(chosen), chosen);
});
