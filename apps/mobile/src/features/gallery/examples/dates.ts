import type { Examples } from '../catalog';

import { more } from './dates/more';
import { one } from './dates/one';

export const examples: Examples<'dates'> = { ...more, ...one };
