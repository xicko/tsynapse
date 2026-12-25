import { commentsIn } from './comments.mjs';
import { readSource, trackedFiles } from './files.mjs';

let failed = false;
for (const path of trackedFiles({ staged: process.argv.includes('--staged') })) {
  if (path === 'pnpm-lock.yaml') continue;
  const { source, generated } = readSource(path);
  if (generated) continue;
  for (const { line, text } of commentsIn(path, source)) {
    console.error(`${path}:${line}: ${text.split('\n')[0].slice(0, 80)}`);
    failed = true;
  }
}

if (failed) console.error('Comments are not allowed. See AGENTS.md, "Code".');
process.exit(failed ? 1 : 0);
