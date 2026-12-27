import { readFile } from 'node:fs/promises';
import { join } from 'node:path';

const line = /^(?:.*\/server\/)?(.+): \d+ runs, \d+ failures$/;

async function readReport(path) {
  const report = await readFile(path, 'utf8').catch((error) => {
    if (error.code === 'ENOENT') return '';
    throw error;
  });
  return report.split('\n').flatMap((entry) => line.exec(entry)?.[1] ?? []);
}

export async function readChanceFailures({ chance = [] }, folder) {
  const reports = await Promise.all(chance.map((path) => readReport(join(folder, path))));
  return reports.flat();
}
