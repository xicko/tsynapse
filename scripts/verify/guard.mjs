import { spawn } from 'node:child_process';
import { createInterface } from 'node:readline';
import { fileURLToPath } from 'node:url';

import { followGroups } from './groups.mjs';
import { takeTurn } from './turn.mjs';

const program = fileURLToPath(import.meta.url);

export function openGuard({ port, folder, onWait, onLost }) {
  const child = spawn(process.execPath, [program, String(port), folder, String(process.pid)], {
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

async function guard([port, folder, pid]) {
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
    await takeTurn({
      port: Number(port),
      holder: { folder, pid: Number(pid) },
      onWait: (holder) => say({ waitsFor: holder }),
    });
    say({ ready: true });
  } catch (error) {
    say({ failure: error.message });
    process.exitCode = 1;
  }
}

if (process.argv[1] === program) await guard(process.argv.slice(2));
