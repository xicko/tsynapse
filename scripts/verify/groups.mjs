import { execFile } from 'node:child_process';
import { setTimeout as wait } from 'node:timers/promises';
import { promisify } from 'node:util';

const run = promisify(execFile);
const signals = ['SIGTERM', 'SIGKILL'];
const patience = 5_000;
const pause = 50;
const interval = 1_000;

function signal(group, name) {
  try {
    process.kill(-group, name);
    return true;
  } catch {
    return false;
  }
}

async function listProcesses() {
  const { stdout } = await run('ps', ['-axo', 'pid=,ppid=,pgid='], { timeout: patience });
  return stdout
    .trim()
    .split('\n')
    .map((line) => line.trim().split(/\s+/).map(Number))
    .filter(([, , group]) => group > 1);
}

function addDescendants(groups, processes) {
  const family = new Set();
  let known;
  do {
    known = family.size;
    for (const [id, parent, group] of processes) {
      if (!groups.has(group) && !family.has(parent)) continue;
      family.add(id);
      groups.add(group);
    }
  } while (family.size > known);
}

export function followGroups(first) {
  const groups = new Set([first]);
  const look = async () => {
    for (const group of groups) if (!signal(group, 0)) groups.delete(group);
    if (groups.size === 0) return true;
    const processes = await listProcesses().catch(() => undefined);
    if (processes) addDescendants(groups, processes);
    return processes !== undefined;
  };
  let finished;
  const watch = async () => {
    while (!finished) {
      await look();
      await wait(interval, undefined, { ref: false });
    }
  };
  const finish = async () => {
    for (const name of signals) {
      const told = new Set();
      const deadline = performance.now() + patience;
      while (performance.now() < deadline) {
        const isComplete = await look();
        if (groups.size === 0) return;
        for (const group of isComplete || name === 'SIGKILL' ? groups : []) {
          if (!told.has(group) && signal(group, name)) told.add(group);
        }
        await wait(pause);
      }
    }
  };
  void watch();
  return { groups, end: () => (finished ??= finish()) };
}
