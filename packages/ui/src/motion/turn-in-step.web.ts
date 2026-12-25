import { useEffect } from 'react';

import type { Turning } from './turn-in-step';

export function useTurnInStep({ part, delay, isRunning }: Turning): void {
  useEffect(() => {
    const element = part.current;
    if (!isRunning || !(element instanceof Element) || !('getAnimations' in element)) return;
    for (const animation of element.getAnimations()) animation.startTime = -delay;
  }, [part, delay, isRunning]);
}
