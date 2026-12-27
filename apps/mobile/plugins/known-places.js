const { readFileSync, writeFileSync } = require('node:fs');
const { join } = require('node:path');

const {
  withDangerousMod,
  withGradleProperties,
  withProjectBuildGradle,
} = require('expo/config-plugins');

const gradle = {
  address: 'https\\://services.gradle.org/distributions/gradle-9.4.1-bin.zip',
  sha256: '2ab2958f2a1e51120c326cad6f385153bb11ee93b3c216c5fccebfdfbb7ec6cb',
};
const jitPack = /^.*jitpack\.io.*\n/gm;
const checksums = 'https://gradle.org/release-checksums/';
const reactNativeAddsIt = 'react.includeJitpackRepository';

function withoutJitPack(change) {
  change.modResults.contents = change.modResults.contents.replaceAll(jitPack, '');
  return change;
}

function withoutThatOfReactNative(change) {
  const others = change.modResults.filter(({ key }) => key !== reactNativeAddsIt);
  change.modResults = [...others, { type: 'property', key: reactNativeAddsIt, value: 'false' }];
  return change;
}

function fixGradle(change) {
  const place = join(change.modRequest.platformProjectRoot, 'gradle', 'wrapper');
  const path = join(place, 'gradle-wrapper.properties');
  const lines = readFileSync(path, 'utf8').trimEnd().split('\n');
  const kept = lines.filter((line) => !line.startsWith('distributionSha256Sum='));
  if (!kept.includes(`distributionUrl=${gradle.address}`)) {
    throw new Error(
      `Expo takes another Gradle now. Put its address and its checksum from ${checksums} into plugins/known-places.js`,
    );
  }
  writeFileSync(path, `${[...kept, `distributionSha256Sum=${gradle.sha256}`].join('\n')}\n`);
  return change;
}

module.exports = (config) => {
  const changed = withProjectBuildGradle(config, withoutJitPack);
  return withDangerousMod(withGradleProperties(changed, withoutThatOfReactNative), [
    'android',
    fixGradle,
  ]);
};
