import type { Examples } from '../catalog';

import { bars } from './charts/bars';
import { drawn } from './charts/drawn';
import { tables } from './charts/tables';

export const examples: Examples<'charts'> = { ...bars, ...drawn, ...tables };
