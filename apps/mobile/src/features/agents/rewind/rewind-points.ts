import type { AgentEvent } from '@tsynapse/api';

import { isShownWhole } from '../sessions/row-space';

export type RewindPoints = ReadonlyMap<number, AgentEvent>;

export function messagesAfterAnswers(events: readonly AgentEvent[]): RewindPoints {
  const points = new Map<number, AgentEvent>();
  let answer: number | undefined;
  for (const event of events) {
    if (event.kind === 'state') continue;
    if (answer !== undefined && event.rewindable && isShownWhole(event)) {
      points.set(answer, event);
    }
    answer = event.kind === 'message' ? event.sequence : undefined;
  }
  return points;
}
