import assert from 'node:assert/strict';
import { test } from 'node:test';

import withGradleMemory from './gradle-memory.js';

test('Gradle has room for the classes of the first build, and is told so once', async () => {
  const config = withGradleMemory({ name: 'app', slug: 'app' });
  const kept = { type: 'property', key: 'org.gradle.parallel', value: 'true' };
  const { modResults } = await config.mods.android.gradleProperties({
    ...config,
    modRequest: { modName: 'gradleProperties', platformProjectRoot: '/', projectRoot: '/' },
    modResults: [
      { type: 'property', key: 'org.gradle.jvmargs', value: '-Xmx2048m -XX:MaxMetaspaceSize=512m' },
      kept,
    ],
  });
  assert.deepEqual(modResults, [
    kept,
    { type: 'property', key: 'org.gradle.jvmargs', value: '-Xmx2048m -XX:MaxMetaspaceSize=1g' },
  ]);
});
