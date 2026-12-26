import { readFileSync } from 'node:fs';

import { lookAtStaged, lookAtText } from './private/look.mjs';

const usage = 'usage: pnpm check:private <file>, or - for a text that comes in';
const folder = process.cwd();
const [given] = process.argv.slice(2);

function look() {
  if (given === '--staged') return lookAtStaged(folder);
  if (given === '-') return lookAtText(folder, 'the text', readFileSync(0, 'utf8'));
  if (given) return lookAtText(folder, given, readFileSync(given, 'utf8'));
  return { problems: [usage] };
}

const { note, problems } = look();
for (const line of [note, ...problems].filter(Boolean)) console.error(line);
process.exit(problems.length === 0 ? 0 : 1);
