import assert from 'node:assert/strict';
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, test } from 'node:test';

import withPhoneFeatures from './app.plugin.js';

let projectRoot;

beforeEach(async () => {
  projectRoot = await mkdtemp(join(tmpdir(), 'tsynapse-plugin-'));
});

afterEach(() => rm(projectRoot, { recursive: true }));

const addFirebaseSettings = () => writeFile(join(projectRoot, 'google-services.json'), '{}');
const configure = (android) =>
  withPhoneFeatures({ name: 'app', android, _internal: { projectRoot } }).android;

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

const plugged = () =>
  withPhoneFeatures({ name: 'app', slug: 'app', android: { package: 'org.example.app' } });
const main = {
  $: { 'android:name': '.MainActivity' },
  'intent-filter': [
    {
      action: [{ $: { 'android:name': 'android.intent.action.MAIN' } }],
      category: [{ $: { 'android:name': 'android.intent.category.LAUNCHER' } }],
    },
  ],
};

test('tells Android once where the targets of the share sheet are described', async () => {
  const config = plugged();
  const run = (activity) =>
    config.mods.android.manifest({
      ...config,
      modRequest: { projectRoot, platformProjectRoot: projectRoot, modName: 'manifest' },
      modResults: {
        manifest: {
          $: {},
          application: [{ $: { 'android:name': '.MainApplication' }, activity: [activity] }],
        },
      },
    });
  const { modResults } = await run(main);
  const [activity] = modResults.manifest.application[0].activity;
  const described = {
    $: {
      'android:name': 'android.app.shortcuts',
      'android:resource': '@xml/tsynapse_share_targets',
    },
  };
  assert.deepEqual(activity['meta-data'], [described]);
  const again = await run(activity);
  const [same] = again.modResults.manifest.application[0].activity;
  assert.deepEqual(same['meta-data'], [described]);
});

test('the process that speaks before the first unlock starts without the app', async () => {
  const config = plugged();
  const application = {
    $: { 'android:name': '.MainApplication', 'tools:replace': 'android:allowBackup' },
    activity: [main],
  };
  const run = (modResults) =>
    config.mods.android.manifest({
      ...config,
      modRequest: { projectRoot, platformProjectRoot: projectRoot, modName: 'manifest' },
      modResults,
    });
  const once = await run({ manifest: { $: {}, application: [application] } });
  const { modResults } = await run(once.modResults);
  assert.equal(modResults.manifest.$['xmlns:tools'], 'http://schemas.android.com/tools');
  assert.deepEqual(modResults.manifest.application[0].$, {
    'android:name': '.MainApplication',
    'android:appComponentFactory': 'expo.modules.tsynapsenative.locked.LockedProcessFactory',
    'tools:replace': 'android:allowBackup,android:appComponentFactory',
  });
});

test('files go to the screen of this app, whatever its id is', async () => {
  const config = plugged();
  await config.mods.android.dangerous({
    ...config,
    modRequest: { projectRoot, platformProjectRoot: projectRoot, modName: 'dangerous' },
  });
  const file = join(projectRoot, 'app/src/main/res/xml/tsynapse_share_targets.xml');
  const text = await readFile(file, 'utf8');
  assert.match(text, /android:targetClass="org\.example\.app\.MainActivity"/);
  assert.match(text, /<category android:name="expo\.modules\.tsynapsenative\.SEND_FILES" \/>/);
  assert.doesNotMatch(text, /text\//);
});
