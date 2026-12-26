import { spawn } from 'node:child_process';
import { createInterface } from 'node:readline';
import { fileURLToPath } from 'node:url';

import { followGroups } from './groups.mjs';
import { takeAllTurns, takeTurn } from './turn.mjs';

const program = fileURLToPath(import.meta.url);

export function openGuard({ ports, alone, folder, minutes, onWait, onLost }) {
  const order = JSON.stringify({ ports, alone, minutes, holder: { folder, pid: process.pid } });
  const child = spawn(process.execPath, [program, order], {
    detached: true,
    stdio: ['pipe', 'pipe', 'inherit'],
  });
  const ended = new Promise((resolve) => {
    child.once('exit', resolve);
    child.once('error', resolve);
  });
  const running = new Set();
  let closing = false;
  const close = async () => {
    closing = true;
    child.stdin.end();
    await ended;
    await Promise.all([...running].map(({ end }) => end()));
  };
  child.stdin.on('error', () => child.stdin.destroy());
  const ready = new Promise((resolve, reject) => {
    createInterface({ input: child.stdout }).on('line', (line) => {
      const news = JSON.parse(line);
      if (news.waitsFor) onWait(news.waitsFor);
      else if (news.failure) reject(new Error(news.failure));
      else resolve();
    });
    ended.then(() => reject(new Error('the guard of this run ended')));
  });
  ready.catch(() => {});
  ended.then(() => closing || onLost());
  return {
    ready,
    close,
    letExit() {
      for (const each of [child, child.stdin, child.stdout]) each.unref();
    },
    follow(group) {
      const followed = followGroups(group);
      running.add(followed);
      child.stdin.write(`add ${group}\n`);
      return async () => {
        await followed.end();
        running.delete(followed);
        child.stdin.write(`remove ${group}\n`);
      };
    },
  };
}

async function guard({ ports, alone, minutes, holder }) {
  const groups = new Set();
  const say = (news) => process.stdout.write(`${JSON.stringify(news)}\n`);
  const finish = async () => {
    await Promise.all([...groups].map((group) => followGroups(group).end()));
    process.exit();
  };
  process.stdout.on('error', () => process.stdout.destroy());
  for (const signal of ['SIGHUP', 'SIGINT', 'SIGTERM']) process.on(signal, finish);
  const orders = createInterface({ input: process.stdin });
  orders.on('close', finish);
  orders.on('line', (order) => {
    const [verb, group] = order.split(' ');
    if (verb === 'add') groups.add(Number(group));
    else groups.delete(Number(group));
  });
  try {
    const take = alone ? takeAllTurns : takeTurn;
    await take({ ports, holder, onWait: (other) => say({ waitsFor: other }) });
    say({ ready: true });
    if (minutes) setTimeout(finish, minutes * 60_000);
  } catch (error) {
    say({ failure: error.message });
    process.exitCode = 1;
  }
}

if (process.argv[1] === program) await guard(JSON.parse(process.argv[2]));
