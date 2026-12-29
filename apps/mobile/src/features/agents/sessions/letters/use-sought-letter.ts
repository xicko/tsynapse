import type { AgentEvent } from '@tsynapse/api';
import { useEffect, useEffectEvent } from 'react';

import { isFolded, letterOf } from './letter';
import { openLetter } from './letter-sheet';

export function useSoughtLetter(
  sessionId: string,
  events: readonly AgentEvent[],
  sequence: number | undefined,
): void {
  const open = useEffectEvent(() => {
    const event = events.find((one) => one.sequence === sequence);
    const letter = event && letterOf(event);
    if (!letter || !isFolded(letter)) return;
    const id = `${sessionId}:${event.sequence.toString()}`;
    openLetter({ id, at: event.at, letter, sessionId });
  });

  useEffect(() => {
    const afterFirstRender = setTimeout(() => open());
    return () => clearTimeout(afterFirstRender);
  }, []);
}
