import { basename } from 'node:path';

import { commentsIn } from './comments.mjs';
import { readSource, trackedFiles } from './files.mjs';

const problems = new Set();
for (const path of trackedFiles({ staged: process.argv.includes('--staged') })) {
  if (path === 'pnpm-lock.yaml') continue;
  const { source, generated } = readSource(path);
  if (generated || source.includes('\0')) continue;
  const comments = commentsIn(path, source);
  if (!comments) {
    const kind = /\.\w+$/.exec(basename(path))?.[0] ?? basename(path);
    problems.add('Say in scripts/comments.mjs how the comments of a new kind of file look.');
    console.error(`${path}: "${kind}" is a new kind of file`);
    continue;
  }
  for (const { line, text } of comments) {
    problems.add(
      'No comments here. Say it with a better name or a smaller function, and put a reason into the commit or into docs/.',
    );
    console.error(`${path}:${line}: ${text.split('\n')[0].slice(0, 80)}`);
  }
}

if (failed) {
  console.error(
    'No comments here. Say it with a better name or a smaller function, and put a reason into the commit or into docs/.',
  );
}
process.exit(failed ? 1 : 0);
