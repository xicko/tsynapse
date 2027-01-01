import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { plan } from './plan.mjs';
import { choosePartsFor } from './quick.mjs';
import { openRepository } from './repository.mjs';
import { newProject } from './testing/project.mjs';

const root = fileURLToPath(new URL('../..', import.meta.url));
const checks = plan({ base: 'origin/main', platform: 'linux' }).flat().slice(1);
const rules = ['comments', 'commit-messages', 'file-size', 'format', 'secrets'];
const server = ['server-cross', 'server-generated', 'server-lint', 'server-tidy'];

function asText(command) {
  if (typeof command !== 'string') return command.join(' ');
  assert.doesNotMatch(command, /['"]/, 'text is split at each space, so quotes hold nothing');
  return command;
}

function chosenFor(...changed) {
  return chosenWith({}, ...changed);
}

function chosenWith(options, ...changed) {
  const select = choosePartsFor(changed, { root, base: 'origin/main', ...options });
  return Object.fromEntries(
    checks.flatMap((planned) => {
      const { check } = select(planned);
      return check ? [[check.name, check.commands.map(asText)]] : [];
    }),
  );
}

const ofDocuments = [
  'node --test scripts/documents.test.mjs',
  'node --test scripts/rules-in-documents.test.mjs',
];
const namesFor = (...changed) => Object.keys(chosenFor(...changed)).sort();
const layout = 'src/app/(hub)/_layout.tsx';

test('a document needs only the rules of the repository and what it names', () => {
  const chosen = chosenFor('docs/setup.md', 'docs/gone.md');
  assert.deepEqual(Object.keys(chosen).sort(), [...rules, 'scripts'].sort());
  assert.deepEqual(chosen.scripts, ofDocuments);
  assert.deepEqual(chosen.format, ['pnpm exec prettier --check --ignore-unknown docs/setup.md']);
  assert.match(chosen.secrets[0], / --log-opts=origin\/main\.\.HEAD /);
});

const missingTexts =
  'pnpm --filter @tsynapse/mobile exec node --test scripts/no-missing-text.test.mjs';

test('a change of the server tests the packages it touches and the whole program', () => {
  const chosen = chosenFor(
    'server/internal/agents/queries.sql',
    'server/internal/agents/service.go',
    'server/internal/database/migrations/20260101000000_agents_more.sql',
    'server/internal/gone/gone.go',
    'server/go.mod',
  );
  assert.deepEqual(chosen['server-test'], [
    'make -C server test PACKAGES=./cmd/tsyn ./internal/agents ./internal/database ./internal/wording',
  ]);
  assert.deepEqual(chosen['server-lint'], ['make -C server lint']);
  const code = ['server/internal/agents/service.go', 'server/internal/database/open.go'];
  assert.deepEqual(chosenFor(...code)['server-lint'], [
    'make -C server lint PACKAGES=./internal/agents ./internal/database MONTEREY_SYSTEMS=darwin',
  ]);
  assert.deepEqual(chosen['apps-test'], [
    'pnpm turbo run @tsynapse/desktop#test @tsynapse/api#test',
  ]);
  const others = ['apps-test', 'client-generated', 'scripts', 'server-test'];
  assert.deepEqual(Object.keys(chosen).sort(), [...rules, ...server, ...others].sort());
});

test('a change of code alone leaves out what only queries and modules need', () => {
  const change = 'server/internal/agents/service.go';
  const chosen = chosenFor(change);
  assert.equal(chosen['server-tidy'], undefined);
  assert.deepEqual(chosen['server-generated'], ['make -C server current-contract']);
  assert.deepEqual(chosenWith({ newImports: true }, change)['server-tidy'], [
    'make -C server tidy',
  ]);
  for (const file of ['internal/agents/queries.sql', 'internal/agents/store/db.go', 'sqlc.yaml']) {
    assert.deepEqual(chosenFor(`server/${file}`)['server-generated'], ['make -C server current']);
  }
  for (const file of ['go.sum', 'monterey/go.mod', 'Makefile']) {
    assert.deepEqual(chosenFor(`server/${file}`)['server-tidy'], ['make -C server tidy']);
  }
});

test('a new version of a library of the server tests the whole program', () => {
  const chosen = chosenFor('server/go.mod', 'server/go.sum');
  assert.deepEqual(chosen['server-test'], ['make -C server test PACKAGES=./cmd/tsyn']);
  assert.equal(chosenFor('server/Makefile')['server-test'], undefined);
});

test('a change of the app is inspected and tested where it is', () => {
  const chosen = chosenFor(`apps/mobile/${layout}`, 'apps/mobile/src/gone.ts');
  const start = 'pnpm --filter @tsynapse/mobile exec';
  assert.deepEqual(chosen['apps-lint'], [
    `${start} eslint --no-warn-ignored --max-warnings 0 ${layout}`,
  ]);
  assert.deepEqual(chosen['apps-types'], ['pnpm turbo run @tsynapse/mobile#typecheck']);
  assert.deepEqual(chosen['apps-test'], [
    `${start} jest --passWithNoTests --filter=../../scripts/verify/beside.cjs --findRelatedTests ${layout}`,
    missingTexts,
  ]);
  const apps = ['apps-lint', 'apps-test', 'apps-types'];
  assert.deepEqual(Object.keys(chosen).sort(), [...apps, ...rules].sort());
});

test('a text without its translation is found where a text can change, and nowhere else', () => {
  const looks = (...files) =>
    (chosenFor(...files)['apps-test'] ?? []).some((command) => command.startsWith(missingTexts));
  assert.ok(looks('apps/mobile/src/language/mn.po'));
  assert.ok(!looks('apps/mobile/src/language/speak.test.ts'));
  const hub = chosenFor('server/internal/agents/service.go')['server-test'];
  assert.match(hub[0], / \.\/internal\/wording$/);
  const onlyTests = chosenFor('server/internal/agents/service_test.go')['server-test'];
  assert.doesNotMatch(onlyTests[0], /wording/);
});

test('the words of a translation are checked wherever one is written', () => {
  const start = 'pnpm --filter @tsynapse/mobile exec node --test';
  const words = 'scripts/translations.test.mjs';
  const testsFor = (file) => chosenFor(file)['apps-test'] ?? [];
  const app = testsFor('apps/mobile/src/language/mn.po');
  assert.deepEqual(app, [`${start} scripts/no-missing-text.test.mjs ${words}`]);
  for (const file of ['mongolian.json', 'mongolian-answers.json']) {
    assert.deepEqual(testsFor(`server/internal/wording/${file}`), [
      'pnpm turbo run @tsynapse/desktop#test @tsynapse/api#test',
      `${start} ${words}`,
    ]);
  }
  const desktop = testsFor('apps/desktop/src-tauri/src/words/mongolian.rs');
  assert.equal(desktop.at(-1), `${start} ${words}`);
  const ours = ['node --test scripts/lint-words.test.mjs'];
  const strings = 'apps/mobile/modules/tsynapse-native/android/src/main/res/values/strings.xml';
  for (const file of ['server/internal/wording/mongolian.json', strings]) {
    assert.deepEqual(chosenFor(file).scripts, ours);
  }
  const program = testsFor('server/internal/wording/text.go');
  assert.ok(program.every((command) => !command.includes(words)));
});

test('of the tests that import a changed file those beside it run', () => {
  const program = `const { filtered } = require('./scripts/verify/beside.cjs')(['src/a/one.test.ts', 'src/b/two.test.ts'].map((file) => require('node:path').resolve(file)));
    console.log(filtered.map((file) => require('node:path').basename(file)).join());`;
  const given = ['--eval', program, '--', '--findRelatedTests', 'src/a/one.ts', 'src/c/three.ts'];
  const output = execFileSync(process.execPath, given, { cwd: root, encoding: 'utf8' });
  assert.equal(output.trim(), 'one.test.ts');
});

test('a shared package checks the types of the app too', () => {
  const chosen = chosenFor('packages/ui/src/components/button.tsx');
  assert.deepEqual(chosen['apps-test'], ['pnpm turbo run @tsynapse/ui#test', missingTexts]);
  assert.deepEqual(chosen['apps-types'], [
    'pnpm turbo run @tsynapse/ui#typecheck @tsynapse/mobile#typecheck',
  ]);
});

test('the contract and new versions of libraries reach what depends on them', () => {
  assert.deepEqual(
    namesFor('packages/api/openapi.json').filter((name) => !rules.includes(name)),
    ['apps-test', 'apps-types', 'client-generated', 'scripts', 'server-generated'],
  );
  const lists = ['node --test scripts/contract/pages.test.mjs'];
  assert.deepEqual(chosenFor('packages/api/openapi.json').scripts, lists);
  const every = chosenFor('pnpm-lock.yaml');
  assert.deepEqual(every.packages, ['pnpm check:packages']);
  assert.deepEqual(every['apps-test'].at(-1), 'pnpm turbo run @tsynapse/mobile#test');
  assert.deepEqual(every['apps-lint'], ['pnpm turbo run lint']);
});

test('a test that is renamed is looked for in the rules that name it', () => {
  const files = [
    'apps/mobile/src/language/speak.test.ts',
    'apps/mobile/modules/tsynapse-native/android/src/test/java/LockTest.kt',
    'apps/desktop/src-tauri/src/words/mod.rs',
  ];
  for (const file of files) assert.ok(chosenFor(file).scripts.includes(ofDocuments[1]), file);
  assert.equal(chosenFor('apps/mobile/src/language/speak.ts').scripts, undefined);
});

test('a migration is compared with the last release', () => {
  const chosen = chosenFor('server/internal/database/migrations/20261222000001_settings.sql');
  assert.deepEqual(chosen.scripts, ['pnpm check:contract']);
});

test('new rules for lint inspect everything and test nothing', () => {
  const chosen = chosenFor('eslint.config.mjs');
  assert.deepEqual(chosen['apps-lint'], ['pnpm turbo run lint']);
  assert.deepEqual(Object.keys(chosen).sort(), [...rules, 'apps-lint'].sort());
});

test('the scripts, the deployment and the client of the API are inspected, too', () => {
  const chosen = chosenFor('scripts/files.mjs', 'deploy/hub.sh', 'packages/api/src/index.ts');
  assert.deepEqual(chosen['apps-lint'], [
    'pnpm --filter @tsynapse/api exec eslint --no-warn-ignored --max-warnings 0 src/index.ts',
    'pnpm exec eslint --no-warn-ignored --max-warnings 0 scripts/files.mjs',
  ]);
});

test('a change of a lint rule or of the values that it reads lints every app', () => {
  for (const file of ['scripts/lint/values.mjs', 'packages/ui/src/theme/values.json']) {
    assert.deepEqual(chosenFor(file)['apps-lint'], ['pnpm turbo run lint']);
  }
});

test('a new script of the repository is no new version of a library', async (t) => {
  const project = await newProject(t);
  const settings = (more) => JSON.stringify({ name: 'project', ...more });
  project.commit('package.json', settings({ scripts: {} }));
  project.git('push', '--quiet', 'origin', 'main');
  const stages = [
    [{ name: 'install', commands: ['true'] }],
    [{ name: 'apps-lint', commands: ['true'] }],
  ];
  project.commit('package.json', settings({ scripts: { merge: 'node merge.mjs' } }));
  const script = await project.verify(stages, { quick: true });
  assert.match(script.output, /^SKIP +apps-lint +nothing of it has changed$/m);
  project.commit('package.json', settings({ devDependencies: { eslint: '9.0.0' } }));
  const library = await project.verify(stages, { quick: true });
  assert.doesNotMatch(library.output, /^SKIP +apps-lint/m);
});

test('native code, scripts and the deployment start their own tests', () => {
  assert.ok(namesFor('apps/desktop/src-tauri/src/lib.rs').includes('desktop'));
  const kotlin = 'apps/mobile/modules/tsynapse-native/android/src/main/java/expo/Any.kt';
  assert.ok(namesFor(kotlin).includes('android'));
  assert.ok(namesFor('apps/mobile/modules/lint.gradle').includes('android'));
  const scripts = chosenFor('scripts/verify/quick.mjs').scripts;
  assert.deepEqual(scripts, ['node --test scripts/**/*.test.mjs']);
  for (const file of ['docs/security.md', 'server/internal/httpx/router_test.go']) {
    assert.deepEqual(chosenFor(file).scripts, ofDocuments);
  }
  const hub = chosenFor('deploy/hub.sh');
  assert.deepEqual(hub['server-test'], ['make -C server test PACKAGES=./internal/programs']);
  assert.deepEqual(hub.scripts, ['node --test deploy/**/*.test.mjs']);
});

test('shell, PowerShell and the workflows are inspected when they change', () => {
  const inspected = (path) =>
    namesFor(path).filter((name) => ['powershell', 'shell', 'workflows'].includes(name));
  for (const path of ['install.sh', '.husky/pre-commit', '.shellcheckrc', '.editorconfig']) {
    assert.deepEqual(inspected(path), ['shell'], path);
  }
  assert.deepEqual(inspected('server/internal/programs/install.ps1'), ['powershell']);
  assert.deepEqual(inspected('scripts/check-powershell.mjs'), ['powershell']);
  assert.deepEqual(inspected('.github/workflows/apps.yml'), ['workflows']);
  assert.deepEqual(inspected('server/tools/actionlint.mod'), ['workflows']);
  assert.deepEqual(inspected('docs/setup.md'), []);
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
  assert.match(last, /^QUICK CHECK PASSED for tree \w+: 3 checks, left out: scrolling$/);
});

test('the static part leaves every test to the quick check and says so', async (t) => {
  const changed = ['server/internal/push/push.go', 'apps/mobile/src/app.tsx', 'scripts/merge.mjs'];
  const select = choosePartsFor(changed, { root, base: 'origin/main', onlyStatic: true });
  const left = checks.filter((check) => select(check).reason === 'left to the quick check');
  assert.deepEqual(left.map(({ name }) => name).sort(), ['apps-test', 'scripts', 'server-test']);
  const project = await newProject(t);
  project.git('switch', '--quiet', '--create', 'change');
  project.commit('server/internal/push/push.go', 'package push\n');
  const stages = [
    [{ name: 'install', commands: ['true'] }],
    [
      { name: 'server-lint', commands: ['true'] },
      { name: 'server-test', commands: ['false'] },
      { name: 'apps-lint', commands: ['false'] },
    ],
  ];
  const { last, output } = await project.verify(stages, { quick: true, onlyStatic: true });
  assert.match(last, /^STATIC CHECK PASSED for tree \w+: 3 checks, left out: server-test$/, output);
});

test('an import of a library is noticed, and one of the own code is not', async (t) => {
  const project = await newProject(t);
  const repository = openRepository(project.folder, process.env);
  const write = (...lines) => project.commit('server/a.go', `package a\n\n${lines.join('\n')}\n`);
  project.commit('server/go.mod', 'module example.com/own/server\n');
  const base = await repository.commit();
  const own = 'example.com/own/server/internal/until';
  write('import (', '\t"fmt"', `\t"${own}"`, ')', 'const text = "https://example.com/a"');
  assert.equal(await repository.importsChanged(base), false);
  const second = await repository.commit();
  write('import (', '\t"fmt"', '\tnames "tailscale.com/util/dnsname"', ')');
  assert.equal(await repository.importsChanged(second), true);
  const third = await repository.commit();
  write('import "fmt"');
  assert.equal(await repository.importsChanged(third), true);
});
