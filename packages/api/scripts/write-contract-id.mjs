import { createHash } from 'node:crypto';
import { readFile, writeFile } from 'node:fs/promises';

const here = (path) => new URL(`../${path}`, import.meta.url);
const contract = JSON.stringify(JSON.parse(await readFile(here('openapi.json'), 'utf8')));
const id = createHash('sha256').update(contract).digest('hex').slice(0, 16);
await writeFile(here('src/contract-id.ts'), `export const contractId = '${id}';\n`);
