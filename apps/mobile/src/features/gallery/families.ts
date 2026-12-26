import { choices } from './families/choices';
import { content } from './families/content';
import { dates } from './families/dates';
import { fields } from './families/fields';
import { popover } from './families/popover';
import { show } from './families/show';
import type { Family } from './specimen';

export const families: readonly Family[] = [choices, fields, dates, popover, show, content];
