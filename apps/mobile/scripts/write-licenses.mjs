import { readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

import { describeWorks } from '../../../scripts/licenses/document.mjs';
import { worksInApps } from '../../../scripts/licenses/npm.mjs';

const root = fileURLToPath(new URL('../../..', import.meta.url));
const exported = fileURLToPath(new URL('../dist', import.meta.url));
const read = (...path) => readFileSync(join(root, ...path), 'utf8').trim();

const inter = {
  name: 'Inter',
  version: '4.1',
  source: 'https://github.com/rsms/inter',
  texts: [read('packages', 'ui', 'assets', 'fonts', 'LICENSE')],
};
const works = describeWorks([inter, ...worksInApps(root)]);
const text = [read('LICENSE'), read('THIRD_PARTY.md'), works].join('\n\n');
writeFileSync(join(exported, 'licenses.txt'), text);
