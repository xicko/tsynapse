import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { trackedFiles } from './files.mjs';
import { findForbiddenImports, findWrongMigrations } from './shape.mjs';

process.chdir(fileURLToPath(new URL('..', import.meta.url)));
const programs = trackedFiles().filter((file) => /^server\/.+\.go$/.test(file));
const sources = new Map(programs.map((file) => [file, readFileSync(file, 'utf8')]));
const wrong = findWrongMigrations('.');
const problems = [...findForbiddenImports(sources), ...(wrong ?? [])];
for (const problem of problems) console.error(problem);
if (!wrong) console.log('Migrations are not compared, because origin/main is not here.');
process.exitCode = problems.length > 0 ? 1 : 0;
