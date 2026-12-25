import { spawnSync } from 'node:child_process';

const mostBytes = 64 * 1024 * 1024;

export function ask(command, options, { folder, environment = {} }) {
  const { status, stdout, error } = spawnSync(command, options, {
    cwd: folder,
    env: { ...process.env, ...environment },
    encoding: 'utf8',
    maxBuffer: mostBytes,
    shell: process.platform === 'win32' && command === 'pnpm',
    stdio: ['ignore', 'pipe', 'inherit'],
  });
  if (error) throw new Error(`${command} could not be started: ${error.message}`);
  if (status !== 0) throw new Error(`${command} ${options[0]} failed`);
  return stdout.trim();
}
