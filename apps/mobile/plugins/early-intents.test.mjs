import assert from 'node:assert/strict';
import { test } from 'node:test';

import withEarlyIntents from './early-intents.js';

const template = `class MainActivity : ReactActivity() {
  override fun getMainComponentName(): String = "main"
}
`;

const config = withEarlyIntents({ name: 'app', slug: 'app' });

async function changed(contents) {
  const { modResults } = await config.mods.android.mainActivity({
    ...config,
    modRequest: { modName: 'mainActivity', platformProjectRoot: '/', projectRoot: '/' },
    modResults: { language: 'kt', contents },
  });
  return modResults.contents;
}

test('a link or a message that comes before the app is in front is what it opens', async () => {
  const once = await changed(template);
  assert.match(once, /if \(wasInFront\) super\.onNewIntent\(intent\) else setIntent\(intent\)/);
  assert.match(once, /getMainComponentName/);
  assert.equal(await changed(once), once);
});

test('another MainActivity is noticed', async () => {
  await assert.rejects(
    () => changed('class MainActivity : Other() {\n}\n'),
    /another MainActivity/,
  );
});
