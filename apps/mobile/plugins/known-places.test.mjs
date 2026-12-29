import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import withKnownPlaces from './known-places.js';

const template = `allprojects {
  repositories {
    google()
    mavenCentral()
    maven { url 'https://www.jitpack.io' }
  }
}
`;

const config = withKnownPlaces({ name: 'app', slug: 'app' });

function projectWith(t, version) {
  const platformProjectRoot = mkdtempSync(join(tmpdir(), 'known-places-'));
  t.after(() => rmSync(platformProjectRoot, { recursive: true, force: true }));
  const wrapper = join(platformProjectRoot, 'gradle', 'wrapper');
  mkdirSync(wrapper, { recursive: true });
  const path = join(wrapper, 'gradle-wrapper.properties');
  const address = `https\\://services.gradle.org/distributions/gradle-${version}-bin.zip`;
  writeFileSync(path, `distributionBase=GRADLE_USER_HOME\ndistributionUrl=${address}\n`);
  const run = () =>
    config.mods.android.dangerous({
      ...config,
      modRequest: { modName: 'dangerous', platformProjectRoot, projectRoot: platformProjectRoot },
    });
  return { run, read: () => readFileSync(path, 'utf8') };
}

test('no library comes from JitPack, where anybody can publish', async () => {
  const { modResults } = await config.mods.android.projectBuildGradle({
    ...config,
    modRequest: { modName: 'projectBuildGradle', platformProjectRoot: '/', projectRoot: '/' },
    modResults: { language: 'groovy', contents: template },
  });
  assert.doesNotMatch(modResults.contents, /jitpack/i);
  assert.match(modResults.contents, /google\(\)\n {4}mavenCentral\(\)\n {2}\}/);
  const properties = await config.mods.android.gradleProperties({
    ...config,
    modRequest: { modName: 'gradleProperties', platformProjectRoot: '/', projectRoot: '/' },
    modResults: [{ type: 'property', key: 'react.includeJitpackRepository', value: 'true' }],
  });
  assert.deepEqual(properties.modResults[0], {
    type: 'property',
    key: 'react.includeJitpackRepository',
    value: 'false',
  });
});

test('a place that has too many requests is asked again for two minutes', async () => {
  const { modResults } = await config.mods.android.gradleProperties({
    ...config,
    modRequest: { modName: 'gradleProperties', platformProjectRoot: '/', projectRoot: '/' },
    modResults: [],
  });
  const valueOf = (name) => Number(modResults.find(({ key }) => key.endsWith(name)).value);
  const pauses = Array.from(
    { length: valueOf('.max.tentatives') - 1 },
    (_, number) => valueOf('.initial.backoff') * 2 ** number,
  );
  assert.equal(
    pauses.reduce((sum, pause) => sum + pause),
    127_000,
  );
});

test('Gradle gets its checksum once, also after a second run', async (t) => {
  const { run, read } = projectWith(t, '9.4.1');
  await run();
  const first = read();
  assert.match(first, /\ndistributionSha256Sum=[0-9a-f]{64}\n$/);
  await run();
  assert.equal(read(), first);
});

test('another Gradle asks for its checksum', async (t) => {
  await assert.rejects(async () => projectWith(t, '9.9.9').run(), /Expo takes another Gradle now/);
});
