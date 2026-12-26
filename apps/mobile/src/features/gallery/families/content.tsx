import type { Family } from '../specimen';

import { contentTables } from './content-tables';

export const content: Family = {
  title: 'Content',
  folder: 'content',
  specimens: [...contentTables],
};
