import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

export const root = fileURLToPath(new URL('../..', import.meta.url));

export function run(command, options, { folder = root, environment = {}, read = false } = {}) {
  const { status, stdout, error } = spawnSync(command, options, {
    cwd: folder,
    env: { ...process.env, ...environment },
    encoding: 'utf8',
    stdio: ['ignore', read ? 'pipe' : 'inherit', 'inherit'],
  });
  if (error) throw new Error(`${command} could not be started: ${error.message}`);
  if (status !== 0) throw new Error(`${command} ${options[0]} failed`);
  return stdout?.trim();
}
