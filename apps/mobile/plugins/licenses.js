const { withAppBuildGradle, withProjectBuildGradle } = require('expo/config-plugins');

const isRelease = "System.getenv('TSYN_ANDROID_KEYSTORE')";
const plugin = 'com.mikepenz.aboutlibraries.plugin';
const download = `buildscript {
    if (${isRelease}) {
        repositories { gradlePluginPortal() }
        dependencies { classpath '${plugin}:aboutlibraries-plugin:15.3.0' }
    }
}
`;
const use = `
if (${isRelease}) {
    apply plugin: '${plugin}'
}
`;

function edited(change, edit) {
  const { language, contents } = change.modResults;
  if (language !== 'groovy') throw new Error('a Gradle file of the app is not in Groovy');
  change.modResults.contents = edit(contents);
  return change;
}

const withDownload = (contents) => (contents.includes(download) ? contents : download + contents);
const withUse = (contents) => (contents.includes(use) ? contents : contents + use);

module.exports = (config) =>
  withAppBuildGradle(
    withProjectBuildGradle(config, (change) => edited(change, withDownload)),
    (change) => edited(change, withUse),
  );
