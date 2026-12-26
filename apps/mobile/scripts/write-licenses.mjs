import { writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { licensesOfApp } from '../../../scripts/licenses/app.mjs';

const root = fileURLToPath(new URL('../../..', import.meta.url));
const exported = fileURLToPath(new URL('../dist/licenses.txt', import.meta.url));
writeFileSync(exported, licensesOfApp(root));
