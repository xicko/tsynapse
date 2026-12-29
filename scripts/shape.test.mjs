import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, renameSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { checkMigrations, findForbiddenImports, findMiscounted } from './shape.mjs';
import { withoutRepository } from './verify/tools.mjs';

const internal = 'github.com/xicko/tsynapse/server/internal';
const using = (...names) =>
  `import (\n${names.map((name) => `\t"${internal}/${name}"`).join('\n')}\n)\n`;
const api = 'huma.Register(api, core.Operation("a", "b"))\n';
const features = [
  ['server/internal/files/api.go', using('core', 'files/store') + api],
  ['server/internal/devices/api.go', using('core', 'jobs/cron', 'nodelink') + api],
  ['server/internal/jobs/api.go', using('core') + api],
];

const found = (...files) => findForbiddenImports(new Map([...features, ...files]));

test('a feature knows no other feature and none of its tables', () => {
  assert.deepEqual(found(), []);
  const problems = found(
    ['server/internal/files/service.go', `package files\n${using('devices')}`],
    ['server/internal/jobs/run/run.go', using('files/store')],
    ['server/internal/httpx/server.go', using('jobs')],
  );
  assert.deepEqual(
    problems.map((problem) => problem.split('.', 2).join('.')),
    [
      'server/internal/files/service.go:3: imports the feature devices',
      'server/internal/jobs/run/run.go:2: imports the feature files',
      'server/internal/httpx/server.go:2: imports the feature jobs',
    ],
  );
  assert.match(problems[0], /interface into internal\/core and connect both in internal\/hub\.$/);
});

test('the hub, the command and tests may know every feature', () => {
  const both = using('files', 'devices');
  const files = ['internal/hub/hub.go', 'internal/hub/move/move.go', 'cmd/tsyn/main.go'];
  const ofTests = ['internal/files/journey_test.go', 'internal/node/agenttest/crew.go'];
  assert.deepEqual(found(...[...files, ...ofTests].map((file) => [`server/${file}`, both])), []);
});

test('a migration of main stays as it is, and a new one may change', (t) => {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-shape-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  const git = (...given) =>
    execFileSync('git', ['-c', 'user.name=me', '-c', 'user.email=me@example.com', ...given], {
      cwd: folder,
      env: withoutRepository(process.env),
      stdio: 'pipe',
    });
  const migrations = join(folder, 'server/internal/database/migrations');
  const nameOf = (number) => `2026010100000${number}.sql`;
  const write = (number, text) => writeFileSync(join(migrations, nameOf(number)), text);
  const names = () =>
    checkMigrations(folder).wrong.map((line) => Number(/(\d+)\.sql/.exec(line)[1]) % 10);
  mkdirSync(migrations, { recursive: true });
  for (const number of [1, 2, 3]) write(number, 'SELECT 1;\n');
  git('init', '--quiet', '--initial-branch=main');
  git('add', '.');
  git('commit', '--quiet', '--message=first');
  assert.deepEqual(checkMigrations(folder), { isCompared: false, wrong: [] });
  git('update-ref', 'refs/remotes/origin/main', 'HEAD');

  write(4, 'SELECT 4;\n');
  git('add', '.');
  git('commit', '--quiet', '--message=second');
  write(4, 'SELECT 5;\n');
  assert.deepEqual(checkMigrations(folder), { isCompared: true, wrong: [] });
  write(1, 'SELECT 2;\n');
  renameSync(join(migrations, nameOf(2)), join(migrations, nameOf(5)));
  assert.deepEqual(names(), [1, 2]);
  git('add', '.');
  git('commit', '--quiet', '--message=third');
  assert.deepEqual(names(), [1, 2, 3, 4, 5]);

  git('checkout', '--quiet', '-B', 'mine', 'main~1');
  git('checkout', '--quiet', '-B', 'theirs', 'main~2');
  write(4, 'SELECT 9;\n');
  git('add', '.');
  git('commit', '--quiet', '--message=fourth');
  git('update-ref', 'refs/remotes/origin/main', 'HEAD');
  git('checkout', '--quiet', 'mine');
  renameSync(join(migrations, nameOf(4)), join(migrations, nameOf(5)));
  git('add', '.');
  git('commit', '--quiet', '--message=fifth');
  git('merge', '--quiet', '--no-commit', '--no-ff', 'theirs');
  assert.deepEqual(names(), []);

  git('commit', '--quiet', '--message=sixth');
  git('checkout', '--quiet', 'theirs');
  write(1, 'SELECT 10;\n');
  git('commit', '--quiet', '--all', '--message=seventh');
  git('update-ref', 'refs/remotes/origin/main', 'HEAD');
  git('checkout', '--quiet', 'mine');
  git('merge', '--quiet', '--no-commit', '--no-ff', 'theirs');
  assert.deepEqual(names(), []);
  write(1, 'SELECT 11;\n');
  assert.deepEqual(names(), [1]);
});

test('the migrations of a day are counted, and none is numbered by a clock', () => {
  const wrongOf = (given, ofMain) =>
    findMiscounted(given, ofMain).map((line) =>
      /^(\S+): its number has to be (\d+)/.exec(line).slice(1),
    );
  const counted = ['20260101000001_a.sql', '20260101000002_b.sql', '20260102000001_c.sql'];
  assert.deepEqual(wrongOf(counted), []);
  assert.deepEqual(wrongOf([...counted, '20260102101112_d.sql', '20260103090000_e.sql']), [
    ['20260102101112_d.sql', '20260102000002'],
    ['20260103090000_e.sql', '20260103000001'],
  ]);
  assert.deepEqual(wrongOf([counted[0], '20260101000003_d.sql']), [
    ['20260101000003_d.sql', '20260101000002'],
  ]);
  assert.deepEqual(wrongOf(['20260101000002_a.sql', ...counted], counted), [
    ['20260101000002_a.sql', '20260101000003'],
  ]);
});
