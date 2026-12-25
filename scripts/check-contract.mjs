import { fileURLToPath } from 'node:url';

import { checkContracts } from './contract/check.mjs';

const { said, broken = [] } = checkContracts(fileURLToPath(new URL('..', import.meta.url)));

for (const line of said) console.log(line);
for (const line of broken) console.error(line);
process.exitCode = broken.length > 0 ? 1 : 0;
