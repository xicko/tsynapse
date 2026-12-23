import assert from 'node:assert/strict';
import { test } from 'node:test';

import withReleaseKey from './release-key.js';

const template = `android {
    buildTypes {
        release {
            signingConfig signingConfigs.debug
        }
    }
}
`;

function build(contents, language = 'groovy') {
  const config = withReleaseKey({ name: 'app', slug: 'app' });
  return config.mods.android.appBuildGradle({
    ...config,
    modRequest: { modName: 'appBuildGradle', platformProjectRoot: '/', projectRoot: '/' },
    modResults: { language, contents },
  });
}

test('the key comes only from the environment, and without it the debug key stays', async () => {
  const { modResults } = await build(template);
  assert.ok(modResults.contents.startsWith(template));
  const added = modResults.contents.slice(template.length);
  assert.match(added, /^\s*def tsynapseKeystore = System\.getenv\('TSYN_ANDROID_KEYSTORE'\)\n/);
  assert.match(added, /\nif \(tsynapseKeystore\) \{\n {4}android \{/);
  assert.match(added, /release \{\s+signingConfig signingConfigs\.tsynapse/);
});

test('a second run changes nothing', async () => {
  const { modResults } = await build(template);
  const again = await build(modResults.contents);
  assert.equal(again.modResults.contents, modResults.contents);
  await assert.rejects(build('', 'kt'), /not in Groovy/);
});
