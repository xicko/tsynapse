import { fileURLToPath } from 'node:url';

import { main } from './verify/cli.mjs';
import { plan } from './verify/plan.mjs';

await main({ folder: fileURLToPath(new URL('..', import.meta.url)), plan });
