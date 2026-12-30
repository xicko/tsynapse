import type { AgentEvent } from '@tsynapse/api';
import { oneOff, scale } from '@tsynapse/ui';

import type { FoldedRow } from '../rewind/forgotten';

import { isFolded, letterOf } from './letters/letter';
import { gap } from './timeline-list-props';

const aboveAMessage = oneOff(28, 'what is asked next stands apart from the answer above it');
export const roundMessage = oneOff(18, 'the corners of what an agent was asked');
export const belowAMessage = scale.space[5] - gap;

export function isShownWhole(event: AgentEvent): boolean {
  if (event.kind !== 'prompt' || event.asked) return false;
  const letter = letterOf(event);
  return !letter || !isFolded(letter);
}

export function spaceAbove(row: FoldedRow): number {
  if (row.kind === 'helper' && row.isBelowAnother) return 0;
  return row.kind === 'event' && isShownWhole(row.events[0]) ? aboveAMessage : gap;
}
