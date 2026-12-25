import { readFile } from 'node:fs/promises';
import { join } from 'node:path';

const line = /^(?:.*\/server\/)?(.+): \d+ runs, \d+ failures$/;

export async function readChanceFailures({ chance }, folder) {
  if (!chance) return [];
  const report = await readFile(join(folder, chance), 'utf8').catch((error) => {
    if (error.code === 'ENOENT') return '';
    throw error;
  });
  return report.split('\n').flatMap((entry) => line.exec(entry)?.[1] ?? []);
}
