import { readFileSync } from 'node:fs';
import { join } from 'node:path';

import { describeWorks } from './document.mjs';
import { worksInApps } from './npm.mjs';

export function licensesOfApp(root, ofThisSystem = []) {
  const read = (...path) => readFileSync(join(root, ...path), 'utf8').trim();
  const inter = {
    name: 'Inter',
    version: '4.1',
    source: 'https://github.com/rsms/inter',
    texts: [read('packages', 'ui', 'assets', 'fonts', 'LICENSE')],
  };
  const lucide = {
    name: 'Lucide',
    source: 'https://github.com/lucide-icons/lucide',
    texts: [read('scripts', 'licenses', 'lucide.txt')],
  };
  const works = describeWorks([inter, lucide, ...worksInApps(root), ...ofThisSystem]);
  return [read('LICENSE'), read('THIRD_PARTY.md'), works].join('\n\n');
}
