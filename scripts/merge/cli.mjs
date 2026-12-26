import { constants } from 'node:os';
import { parseArgs } from 'node:util';

import { mergePort } from '../verify/turn.mjs';
import { mergeRequest } from './run.mjs';

const usage = 'usage: pnpm merge <number> [--static | --quick] [--only-check]';
const signals = ['SIGHUP', 'SIGINT', 'SIGTERM'];

export function readOptions(given) {
  const { positionals, values } = parseArgs({
    args: given,
    allowPositionals: true,
    options: {
      static: { type: 'boolean', default: false },
      quick: { type: 'boolean', default: false },
      'only-check': { type: 'boolean', default: false },
    },
  });
  if (positionals.length !== 1 || !/^#?[1-9]\d*$/.test(positionals[0])) {
    throw new Error('name one pull request by its number');
  }
  if (values.quick && values.static) throw new Error('--static and --quick exclude each other');
  return {
    number: Number(positionals[0].replace('#', '')),
    depth: ['static', 'quick'].find((name) => values[name]),
    onlyCheck: values['only-check'],
  };
}

function readOptionsOrEnd() {
  try {
    return readOptions(process.argv.slice(2));
  } catch (error) {
    console.error(`${error.message}\n${usage}`);
    process.exit(2);
  }
}

export async function main({ folder }) {
  const options = readOptionsOrEnd();
  for (const name of signals) process.on(name, () => process.exit(128 + constants.signals[name]));
  const passes = await mergeRequest({
    ...options,
    folder,
    environment: process.env,
    port: mergePort,
    write: (text) => process.stdout.write(text),
  });
  process.stdout.write('', () => process.exit(passes ? 0 : 1));
}
