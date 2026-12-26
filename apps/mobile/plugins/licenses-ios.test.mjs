import assert from 'node:assert/strict';
import { test } from 'node:test';

import withLicenses from './licenses-ios.js';

function build(modName, modResults) {
  const config = withLicenses({ name: 'app', slug: 'app' });
  const modRequest = { modName, projectName: 'app', platformProjectRoot: '/', projectRoot: '/' };
  return config.mods.ios[modName]({ ...config, modRequest, modResults });
}

test('CocoaPods hands its libraries to the script once', async () => {
  const { modResults } = await build('podfile', { contents: "target 'app' do\nend\n" });
  assert.ok(modResults.contents.startsWith("target 'app' do\nend\n"));
  assert.match(
    modResults.contents,
    /post_integrate do \|installer\|[\s\S]+write-iphone-licenses\.mjs/,
  );
  const again = await build('podfile', { contents: modResults.contents });
  assert.equal(again.modResults.contents, modResults.contents);
});

test('a project that has the file already stays as it is', async () => {
  const asked = [];
  const project = { hasFile: (path) => asked.push(path) };
  await build('xcodeproj', project);
  assert.deepEqual(asked, ['app/licenses.txt']);
});
