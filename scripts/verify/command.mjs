import { spawn } from 'node:child_process';
import { open } from 'node:fs/promises';

import { endGroup } from './groups.mjs';

const minute = 60_000;

function describe(code, signal) {
  if (signal) return `ended by ${signal}`;
  return code === 0 ? undefined : `exit code ${code}`;
}

function runCommand(command, { folder, environment, output, guard, minutes, signal }) {
  const [program, ...rest] = command.split(' ');
  return new Promise((resolve) => {
    if (signal.aborted) return resolve('stopped');
    const child = spawn(program, rest, {
      cwd: folder,
      detached: true,
      env: environment,
      stdio: ['ignore', output, output],
    });
    child.once('error', (error) => resolve(`did not start: ${error.message}`));
    if (child.pid === undefined) return;
    guard.add(child.pid);
    let isLate = false;
    const timer = setTimeout(() => {
      isLate = true;
      void endGroup(child.pid);
    }, minutes * minute);
    child.once('exit', async (code, name) => {
      clearTimeout(timer);
      await endGroup(child.pid);
      guard.remove(child.pid);
      resolve(isLate ? `did not finish within ${minutes} minutes` : describe(code, name));
    });
  });
}

export async function runCommands(check, { log, ...options }) {
  const output = await open(log, 'w');
  try {
    const settings = {
      ...options,
      output: output.fd,
      environment: { ...options.environment, ...check.environment },
      minutes: check.minutes ?? 15,
    };
    for (const command of check.commands) {
      const problem = await runCommand(command, settings);
      if (problem) return `${command}: ${problem}`;
    }
    return undefined;
  } finally {
    await output.close();
  }
}
