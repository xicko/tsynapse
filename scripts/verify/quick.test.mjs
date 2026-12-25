import assert from 'node:assert/strict';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { plan } from './plan.mjs';
import { choosePartsFor } from './quick.mjs';
import { newProject } from './testing/project.mjs';

const root = fileURLToPath(new URL('../..', import.meta.url));
const checks = plan({ base: 'origin/main', platform: 'linux' }).flat().slice(1);
const rules = ['comments', 'commit-messages', 'file-size', 'format', 'secrets'];
const server = ['server-cross', 'server-generated', 'server-lint', 'server-tidy'];

function chosenFor(...changed) {
  const select = choosePartsFor(changed, root);
  return Object.fromEntries(
    checks.flatMap((planned) => {
      const { check } = select(planned);
      return check
        ? [[check.name, check.commands.map((command) => [command].flat().join(' '))]]
        : [];
    }),
  );
}

const namesFor = (...changed) => Object.keys(chosenFor(...changed)).sort();

test('a document needs only the rules of the repository', () => {
  assert.deepEqual(namesFor('docs/setup.md'), rules);
});

test('a change of the server tests the packages it touches', () => {
  const chosen = chosenFor(
    'server/internal/agents/queries.sql',
    'server/internal/agents/service.go',
    'server/internal/database/migrations/20260101000000_agents_more.sql',
    'server/internal/gone/gone.go',
    'server/go.mod',
  );
  assert.deepEqual(chosen['server-test'], [
    'make -C server test PACKAGES=./internal/agents ./internal/database',
  ]);
  const small = 'pnpm turbo run @tsynapse/desktop#test @tsynapse/api#test';
  assert.deepEqual(chosen['apps-test'], [small]);
  const others = ['apps-test', 'client-generated', 'server-test'];
  assert.deepEqual(Object.keys(chosen).sort(), [...rules, ...server, ...others].sort());
});

test('a change of the app runs the tests that belong to its files', () => {
  const chosen = chosenFor('apps/mobile/src/app/(hub)/_layout.tsx', 'apps/mobile/src/gone.ts');
  assert.deepEqual(chosen['apps-test'], [
    'pnpm --filter @tsynapse/mobile exec jest --passWithNoTests --findRelatedTests src/app/(hub)/_layout.tsx',
  ]);
  assert.deepEqual(chosen['apps-lint'], [
    'pnpm turbo run @tsynapse/mobile#lint @tsynapse/mobile#typecheck @tsynapse/api#typecheck @tsynapse/ui#typecheck',
  ]);
  assert.deepEqual(Object.keys(chosen).sort(), [...rules, 'apps-lint', 'apps-test'].sort());
});

test('a shared package checks the types of the app too', () => {
  const chosen = chosenFor('packages/ui/src/components/button.tsx');
  assert.deepEqual(chosen['apps-test'], ['pnpm turbo run @tsynapse/ui#test']);
  assert.match(chosen['apps-lint'][0], /@tsynapse\/mobile#typecheck/);
  assert.doesNotMatch(chosen['apps-lint'][0], /@tsynapse\/mobile#lint/);
});

test('the contract and new versions of libraries reach what depends on them', () => {
  assert.deepEqual(
    namesFor('packages/api/openapi.json').filter((name) => !rules.includes(name)),
    ['apps-lint', 'apps-test', 'client-generated', 'server-generated'],
  );
  const every = chosenFor('pnpm-lock.yaml');
  assert.equal(every['apps-test'].at(-1), 'pnpm turbo run @tsynapse/mobile#test');
  assert.match(
    every['apps-lint'][0],
    /@tsynapse\/desktop#lint @tsynapse\/mobile#lint @tsynapse\/ui#lint/,
  );
});

test('native code, scripts and the deployment start their own tests', () => {
  assert.ok(namesFor('apps/desktop/src-tauri/src/lib.rs').includes('desktop'));
  const kotlin = 'apps/mobile/modules/tsynapse-native/android/src/main/java/expo/Any.kt';
  assert.ok(namesFor(kotlin).includes('android'));
  assert.ok(namesFor('scripts/verify/quick.mjs').includes('scripts'));
  const hub = chosenFor('deploy/hub.sh');
  assert.deepEqual(hub['server-test'], ['make -C server test PACKAGES=./internal/programs']);
  assert.ok('scripts' in hub);
});

test('a quick run names what it left out', async (t) => {
  const project = await newProject(t);
  project.git('switch', '--quiet', '--create', 'change');
  project.commit('docs/new.md', 'new\n');
  const stages = [
    [{ name: 'install', commands: ['true'] }],
    [
      { name: 'comments', commands: ['true'] },
      { name: 'server-test', commands: ['false'] },
      { name: 'scrolling', commands: ['false'] },
    ],
  ];
  const { passes, output, last } = await project.verify(stages, { quick: true });
  assert.equal(passes, true, output);
  assert.match(output, /^SKIP +server-test +nothing of it has changed$/m);
  assert.match(output, /^SKIP +scrolling +only in the full check$/m);
  assert.match(
    last,
    /^QUICK CHECK PASSED for tree \w+: 3 checks, left out: server-test, scrolling$/,
  );
});
