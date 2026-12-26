import { buttons } from './groups/buttons';
import { fields } from './groups/fields';
import { motions } from './groups/motion';
import { rows } from './groups/rows';
import { states } from './groups/states';
import { windows } from './groups/windows';
import type { SpecimenGroup } from './specimen';

export const specimenGroups: readonly SpecimenGroup[] = [
  buttons,
  fields,
  rows,
  states,
  windows,
  motions,
];
