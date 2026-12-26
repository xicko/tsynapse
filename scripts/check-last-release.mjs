import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

import { lastRelease } from './last-release.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const work = mkdtempSync(join(tmpdir(), 'tsynapse-last-release-'));

function run(command, options, { folder = root, environment = {} } = {}) {
  const { status, error } = spawnSync(command, options, {
    cwd: folder,
    env: { ...process.env, ...environment },
    stdio: ['ignore', 'inherit', 'inherit'],
  });
  if (error) throw new Error(`${command} could not be started: ${error.message}`);
  if (status !== 0) throw new Error(`${command} ${options[0]} failed`);
}

function check({ name, isMarked }) {
  if (!isMarked) console.log(`No release is marked here, so ${name} takes its place.`);
  const archive = join(work, 'server.tar');
  const program = join(work, 'tsyn');
  run('git', ['archive', '--output', archive, name, 'server']);
  run('tar', ['-xf', archive, '-C', work]);
  run('go', ['build', '-trimpath', '-o', program, './cmd/tsyn'], { folder: join(work, 'server') });
  run(
    'go',
    [
      'test',
      '-trimpath',
      '-count=1',
      '-v',
      '-run',
      '^TestTheLastReleaseWorksWithThisOne$',
      './cmd/tsyn',
    ],
    {
      folder: join(root, 'server'),
      environment: { TSYN_TEST_LAST_RELEASE: program },
    },
  );
  console.log(`${name} works with this version`);
}

try {
  const release = lastRelease(root);
  if (release) check(release);
  else console.log('There is no release and no main branch to compare with.');
} catch (error) {
  console.error(`check:last-release: ${error.message}`);
  process.exitCode = 1;
} finally {
  rmSync(work, { recursive: true, force: true });
}
