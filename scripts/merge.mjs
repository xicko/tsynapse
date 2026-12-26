import { fileURLToPath } from 'node:url';

import { main } from './merge/cli.mjs';

await main({ folder: fileURLToPath(new URL('..', import.meta.url)) });
