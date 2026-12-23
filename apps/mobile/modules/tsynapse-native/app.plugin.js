const { existsSync } = require('node:fs');
const { mkdir, writeFile } = require('node:fs/promises');
const { join } = require('node:path');
const { AndroidConfig, withAndroidManifest, withDangerousMod } = require('expo/config-plugins');

const googleServices = 'google-services.json';
const shortcuts = 'android.app.shortcuts';
const shareTargets = 'tsynapse_share_targets';
const mediaTypes = ['image/*', 'video/*', 'audio/*', 'application/*'];

function withPushMessages(config) {
  const projectRoot = config._internal?.projectRoot ?? process.cwd();
  if (config.android?.googleServicesFile || !existsSync(join(projectRoot, googleServices))) {
    return config;
  }
  return { ...config, android: { ...config.android, googleServicesFile: `./${googleServices}` } };
}

function describeShareTargets(applicationId) {
  const types = mediaTypes.map((type) => `    <data android:mimeType="${type}" />`);
  return [
    '<shortcuts xmlns:android="http://schemas.android.com/apk/res/android">',
    `  <share-target android:targetClass="${applicationId}.MainActivity">`,
    ...types,
    '    <category android:name="expo.modules.tsynapsenative.SEND_FILES" />',
    '  </share-target>',
    '</shortcuts>',
    '',
  ].join('\n');
}

function withShareTargets(config) {
  const declared = withAndroidManifest(config, (change) => {
    const activity = AndroidConfig.Manifest.getMainActivityOrThrow(change.modResults);
    const others = (activity['meta-data'] ?? []).filter(({ $ }) => $['android:name'] !== shortcuts);
    const resource = { 'android:name': shortcuts, 'android:resource': `@xml/${shareTargets}` };
    activity['meta-data'] = [...others, { $: resource }];
    return change;
  });
  return withDangerousMod(declared, [
    'android',
    async (change) => {
      const folder = join(change.modRequest.platformProjectRoot, 'app/src/main/res/xml');
      await mkdir(folder, { recursive: true });
      const text = describeShareTargets(change.android.package);
      await writeFile(join(folder, `${shareTargets}.xml`), text);
      return change;
    },
  ]);
}

module.exports = (config) => withShareTargets(withPushMessages(config));
