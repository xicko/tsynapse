import { families } from './families';
import { buttons } from './groups/buttons';
import { charts } from './groups/charts';
import { facts } from './groups/facts';
import { fields } from './groups/fields';
import { messages } from './groups/messages';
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
  messages,
  charts,
  facts,
  motions,
  ...families.filter(({ specimens }) => specimens.length > 0),
];
