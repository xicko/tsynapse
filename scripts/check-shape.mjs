import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { trackedFiles } from './files.mjs';
import { findChangedMigrations, findForbiddenImports } from './shape.mjs';

process.chdir(fileURLToPath(new URL('..', import.meta.url)));
const programs = trackedFiles().filter((file) => /^server\/.+\.go$/.test(file));
const sources = new Map(programs.map((file) => [file, readFileSync(file, 'utf8')]));
const changed = findChangedMigrations('.');
const problems = [...findForbiddenImports(sources), ...(changed ?? [])];
for (const problem of problems) console.error(problem);
if (!changed) console.log('Migrations are not compared, because origin/main is not here.');
process.exitCode = problems.length > 0 ? 1 : 0;
