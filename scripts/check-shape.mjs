import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { trackedFiles } from './files.mjs';
import { checkMigrations, findForbiddenImports } from './shape.mjs';

process.chdir(fileURLToPath(new URL('..', import.meta.url)));
const programs = trackedFiles().filter((file) => /^server\/.+\.go$/.test(file));
const sources = new Map(programs.map((file) => [file, readFileSync(file, 'utf8')]));
const { isCompared, wrong } = checkMigrations('.');
const problems = [...findForbiddenImports(sources), ...wrong];
for (const problem of problems) console.error(problem);
if (!isCompared) {
  console.log('No origin/main with counted migrations is here, so none is compared with it.');
}
process.exitCode = problems.length > 0 ? 1 : 0;
