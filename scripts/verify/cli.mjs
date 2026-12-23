import { constants } from 'node:os';
import { parseArgs } from 'node:util';

import { verify } from './run.mjs';
import { capacityOf, gentleCapacity } from './schedule.mjs';

const usage = 'usage: pnpm verify [--all] [--gentle] [--base origin/main]';
const signals = ['SIGHUP', 'SIGINT', 'SIGTERM'];

function readOptions() {
  try {
    return parseArgs({
      options: {
        all: { type: 'boolean', default: false },
        gentle: { type: 'boolean', default: false },
        base: { type: 'string', default: 'origin/main' },
      },
    }).values;
  } catch (error) {
    console.error(`${error.message}\n${usage}`);
    process.exit(2);
  }
}

export async function main({ folder, plan, port }) {
  process.exitCode = 1;
  const { all, base, gentle } = readOptions();
  const interrupted = new AbortController();
  let failure = 1;
  for (const name of signals) {
    process.on(name, () => {
      failure = 128 + constants.signals[name];
      interrupted.abort(`stopped by ${name}`);
    });
  }
  const parent = process.ppid;
  setInterval(() => {
    if (process.ppid !== parent) interrupted.abort('the program that started it ended');
  }, 500).unref();

  const passes = await verify({
    folder,
    base,
    all,
    port,
    capacity: gentle ? gentleCapacity() : capacityOf(),
    stages: plan({ base, platform: process.platform }),
    signal: interrupted.signal,
    write: (text) => process.stdout.write(text),
  });
  process.stdout.write('', () => process.exit(passes ? 0 : failure));
}
