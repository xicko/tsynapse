import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

import { parse } from 'yaml';

const read = (file) => readFileSync(new URL(`../${file}`, import.meta.url), 'utf8');

test('no npm package runs a script when it is installed, and none is younger than a day', () => {
  const settings = parse(read('pnpm-workspace.yaml'));
  assert.ok(settings.minimumReleaseAge >= 24 * 60);
  assert.deepEqual(
    Object.values(settings.allowBuilds).filter((isAllowed) => isAllowed !== false),
    [],
  );
  const around = ['onlyBuiltDependencies', 'dangerouslyAllowAllBuilds', 'minimumReleaseAgeExclude'];
  assert.deepEqual(
    around.filter((name) => name in settings),
    [],
  );
});

test('a package with less proof of its origin than before is refused', () => {
  const { scripts } = JSON.parse(read('package.json'));
  assert.match(scripts['check:packages'], /--frozen-lockfile .*--trust-policy=no-downgrade$/);
});
