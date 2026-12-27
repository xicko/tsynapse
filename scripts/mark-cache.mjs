import { existsSync, mkdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

const mark = `Signature: 8a477f597d28d172789f06886806bc55
# Everything in this folder can be made again, so it may be deleted.
# See https://bford.info/cachedir/
`;

export function markAsCache(folder) {
  mkdirSync(folder, { recursive: true });
  const file = join(folder, 'CACHEDIR.TAG');
  if (!existsSync(file)) writeFileSync(file, mark);
}

if (import.meta.main) process.argv.slice(2).forEach(markAsCache);
