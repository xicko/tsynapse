import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, renameSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { findForbiddenImports, findWrongMigrations } from './shape.mjs';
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
  const write = (name, text) => writeFileSync(join(migrations, name), text);
  const names = () => findWrongMigrations(folder).map((line) => /(\d+)\.sql/.exec(line)[1]);
  mkdirSync(migrations, { recursive: true });
  for (const name of ['1.sql', '2.sql', '3.sql']) write(name, 'SELECT 1;\n');
  git('init', '--quiet', '--initial-branch=main');
  git('add', '.');
  git('commit', '--quiet', '--message=first');
  assert.equal(findWrongMigrations(folder), undefined);
  git('update-ref', 'refs/remotes/origin/main', 'HEAD');

  write('4.sql', 'SELECT 4;\n');
  git('add', '.');
  git('commit', '--quiet', '--message=second');
  write('4.sql', 'SELECT 5;\n');
  assert.deepEqual(names(), []);
  write('1.sql', 'SELECT 2;\n');
  renameSync(join(migrations, '2.sql'), join(migrations, '5.sql'));
  assert.deepEqual(names(), ['1', '2']);
  git('add', '.');
  git('commit', '--quiet', '--message=third');
  assert.deepEqual(names(), ['1', '2']);

  write('20261226223000_a.sql', 'SELECT 6;\n');
  write('20261226223017_b.sql', 'SELECT 7;\n');
  write('3_c.sql', 'SELECT 8;\n');
  git('add', '.');
  const [, , round, twin, ...more] = findWrongMigrations(folder);
  assert.match(round, /20261226223000_a\.sql: has a time without seconds/);
  assert.match(twin, /3_c\.sql: has the time of \S+\/3\.sql\./);
  assert.deepEqual(more, []);

  git('rm', '--quiet', '-r', '--cached', '.');
  git('checkout', '--quiet', '--force', '-B', 'mine', 'main~1');
  git('checkout', '--quiet', '-B', 'theirs', 'main~2');
  write('20261226230000_d.sql', 'SELECT 9;\n');
  git('add', '.');
  git('commit', '--quiet', '--message=fourth');
  git('update-ref', 'refs/remotes/origin/main', 'HEAD');
  git('checkout', '--quiet', 'mine');
  git('merge', '--quiet', '--no-commit', '--no-ff', 'theirs');
  assert.deepEqual(names(), []);

  git('commit', '--quiet', '--message=fifth');
  git('checkout', '--quiet', 'theirs');
  write('1.sql', 'SELECT 10;\n');
  git('commit', '--quiet', '--all', '--message=sixth');
  git('update-ref', 'refs/remotes/origin/main', 'HEAD');
  git('checkout', '--quiet', 'mine');
  git('merge', '--quiet', '--no-commit', '--no-ff', 'theirs');
  assert.deepEqual(names(), []);
  write('1.sql', 'SELECT 11;\n');
  assert.deepEqual(names(), ['1']);
});
