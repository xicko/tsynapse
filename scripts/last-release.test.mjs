import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { lastRelease, markRelease } from './last-release.mjs';
import { withoutRepository } from './verify/tools.mjs';

function repository(t) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-releases-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  let day = 1;
  const git = (...options) => {
    const { status, stderr } = spawnSync('git', options, {
      cwd: folder,
      encoding: 'utf8',
      env: {
        ...withoutRepository(process.env),
        GIT_AUTHOR_DATE: `2026-12-0${day}T00:00:00Z`,
        GIT_COMMITTER_DATE: `2026-12-0${day}T00:00:00Z`,
        GIT_CONFIG_GLOBAL: '/dev/null',
      },
    });
    assert.equal(status, 0, stderr);
  };
  git('init', '--quiet', '--initial-branch=main');
  git('config', 'user.name', 'me');
  git('config', 'user.email', 'me@example.com');
  const commit = () => {
    day += 1;
    git('commit', '--quiet', '--allow-empty', '--message', `day ${day}`);
  };
  commit();
  return { folder, git, commit };
}

test('the last release is the newest mark below this commit', (t) => {
  const { folder, git, commit } = repository(t);
  assert.equal(lastRelease(folder), undefined);
  git('update-ref', 'refs/remotes/origin/main', 'HEAD');
  const shared = lastRelease(folder);
  assert.equal(shared.isMarked, false);
  assert.match(shared.name, /^[0-9a-f]{12}$/);

  assert.equal(markRelease(folder, '2026-12-02-abc'), 'released/2026-12-02-abc');
  commit();
  git('tag', 'v1.0.0');
  git('tag', 'something-else');
  assert.deepEqual(lastRelease(folder), { name: 'released/2026-12-02-abc', isMarked: true });
  commit();
  assert.deepEqual(lastRelease(folder), { name: 'v1.0.0', isMarked: true });

  git('switch', '--quiet', '--create', 'aside', 'HEAD~1');
  commit();
  git('tag', 'released/aside');
  git('switch', '--quiet', 'main');
  assert.equal(lastRelease(folder).name, 'v1.0.0');
});

test('without a mark, what came to main in the meantime does not count', (t) => {
  const { folder, git, commit } = repository(t);
  git('update-ref', 'refs/remotes/origin/main', 'HEAD');
  const before = lastRelease(folder);
  git('switch', '--quiet', '--create', 'newer');
  commit();
  git('update-ref', 'refs/remotes/origin/main', 'HEAD');
  git('switch', '--quiet', 'main');
  commit();
  assert.deepEqual(lastRelease(folder), before);
});

test('the same version can be marked again', (t) => {
  const { folder } = repository(t);
  assert.equal(markRelease(folder, 'one'), 'released/one');
  assert.equal(markRelease(folder, 'one'), 'released/one');
});
