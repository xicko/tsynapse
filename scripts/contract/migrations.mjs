import { spawnSync } from 'node:child_process';

import { findMiscounted } from '../shape.mjs';

export const migrations = 'server/internal/database/migrations';

export function changedMigrations(folder, reference) {
  const list = (...given) => {
    const { status, stdout, stderr, error } = spawnSync(
      'git',
      [...given, '--name-only', '-z', reference, '--', migrations],
      { cwd: folder, encoding: 'utf8' },
    );
    if (error) throw new Error(`Git could not be started: ${error.message}`);
    if (status !== 0) throw new Error(`Git cannot compare the migrations:\n${stderr.trim()}`);
    return stdout.split('\0').filter(Boolean);
  };
  if (findMiscounted(list('ls-tree', '-r')).length > 0) return undefined;
  return list('diff', '--no-renames', '--diff-filter=a');
}
