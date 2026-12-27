import type { Examples } from '../catalog';

import { fromLists } from './choices/from-lists';
import { inLine } from './choices/in-line';
import { inRows } from './choices/in-rows';
import { onAndOff } from './choices/on-and-off';

export const examples: Examples<'choices'> = { ...fromLists, ...inLine, ...inRows, ...onAndOff };
