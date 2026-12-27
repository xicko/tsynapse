import { statSync } from 'node:fs';

import { readSource, trackedFiles } from './files.mjs';

const limit = 500;
const instructions = 'AGENTS.md';
const mostBytes = 4096;
const sources = /\.(go|ts|tsx|js|jsx|mjs|kt|swift|rs)$/;
let failed = false;

for (const path of trackedFiles().filter((file) => sources.test(file))) {
  const { source, generated } = readSource(path);
  const lines = source.split('\n').filter((line) => line.trim() !== '').length;
  if (!generated && lines > limit) {
    console.error(`${path}: ${lines} lines, the limit is ${limit}.`);
    failed = true;
  }
}

if (failed) {
  console.error(
    'Move one topic with everything that belongs to it into a file of its own in the same folder, and name the file after the topic.',
  );
}

const bytes = statSync(instructions).size;
if (bytes > mostBytes) {
  console.error(
    `${instructions}: ${bytes} bytes, the limit is ${mostBytes}. Every agent reads it each time. Let a check say what a check can find, and take out what the code shows.`,
  );
  failed = true;
}
process.exit(failed ? 1 : 0);
