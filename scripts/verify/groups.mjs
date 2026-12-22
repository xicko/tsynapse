import { setTimeout as wait } from 'node:timers/promises';

const grace = 5_000;
const pause = 50;

function signal(group, name) {
  try {
    process.kill(-group, name);
    return true;
  } catch {
    return false;
  }
}

export async function endGroup(group) {
  if (!signal(group, 'SIGTERM')) return;
  for (let waited = 0; waited < grace; waited += pause) {
    await wait(pause);
    if (!signal(group, 0)) return;
  }
  signal(group, 'SIGKILL');
}
