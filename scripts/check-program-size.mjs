import { readFileSync, statSync } from 'node:fs';

import { growthOf } from './program-size.mjs';

const known = new URL('../server/program-sizes.json', import.meta.url);
const [platform, program] = process.argv.slice(2);
if (!program) throw new Error('name the platform and the program');

const { size } = statSync(program);
const growth = growthOf(platform, size, JSON.parse(readFileSync(known, 'utf8')));

console.log(`tsyn for ${platform} has ${(size / 1_000_000).toFixed(1)} MB`);
if (growth) {
  console.error(
    `${growth}. Every computer loads and keeps it, so look for the import that did it. When it has to be, write the new size into server/program-sizes.json and say why in the pull request.`,
  );
  process.exitCode = 1;
}
