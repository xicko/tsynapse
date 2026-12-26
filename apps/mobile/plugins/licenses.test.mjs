import assert from 'node:assert/strict';
import { test } from 'node:test';

import withLicenses from './licenses.js';

function build(modName, contents, language = 'groovy') {
  const config = withLicenses({ name: 'app', slug: 'app' });
  return config.mods.android[modName]({
    ...config,
    modRequest: { modName, platformProjectRoot: '/', projectRoot: '/' },
    modResults: { language, contents },
  });
}

test('only a release loads the plugin that lists the libraries', async () => {
  const root = (await build('projectBuildGradle', 'allprojects {}\n')).modResults.contents;
  assert.match(root, /^buildscript \{\n {4}if \(System\.getenv\('TSYN_ANDROID_KEYSTORE'\)\) \{/);
  assert.ok(root.endsWith('}\nallprojects {}\n'));
  const app = (await build('appBuildGradle', 'android {}\n')).modResults.contents;
  assert.ok(app.startsWith('android {}\n'));
  const [, inRelease] = app.split("\nif (System.getenv('TSYN_ANDROID_KEYSTORE')) {\n");
  assert.match(inRelease, /^ {4}aboutLibraries \{ offlineMode = true \}$/m);
  assert.match(inRelease, /^ {4}apply plugin: [\s\S]+ disambiguationRules\.add\(PreferRelease\)/);
});

test('a second run changes nothing', async () => {
  for (const modName of ['projectBuildGradle', 'appBuildGradle']) {
    const { modResults } = await build(modName, 'android {}\n');
    const again = await build(modName, modResults.contents);
    assert.equal(again.modResults.contents, modResults.contents);
    await assert.rejects(build(modName, '', 'kt'), /not in Groovy/);
  }
});
