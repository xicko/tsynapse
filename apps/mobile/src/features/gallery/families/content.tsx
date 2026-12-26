import type { Family } from '../specimen';

import { contentCharts } from './content-charts';
import { contentParts } from './content-parts';
import { contentTables } from './content-tables';

export const content: Family = {
  title: 'Content',
  folder: 'content',
  specimens: [...contentTables, ...contentCharts, ...contentParts],
};
