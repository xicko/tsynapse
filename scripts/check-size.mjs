import { readSource, trackedFiles } from './files.mjs';

const limit = 500;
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
process.exit(failed ? 1 : 0);
