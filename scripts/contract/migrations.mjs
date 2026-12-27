import { spawnSync } from 'node:child_process';

export const migrations = 'server/internal/database/migrations';

export function changedMigrations(folder, reference) {
  const { status, stdout, stderr, error } = spawnSync(
    'git',
    [
      ...['diff', '--name-only', '--no-renames', '--diff-filter=a', '-z'],
      ...[reference, '--', migrations],
    ],
    { cwd: folder, encoding: 'utf8' },
  );
  if (error) throw new Error(`Git could not be started: ${error.message}`);
  if (status !== 0) throw new Error(`Git cannot compare the migrations:\n${stderr.trim()}`);
  return stdout.split('\0').filter(Boolean);
}
