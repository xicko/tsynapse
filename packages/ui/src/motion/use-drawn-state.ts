import { useEffect, useState } from 'react';

import { motion } from '../theme/motion';

import type { RingState } from './ring-marks';

type Rest = 'none' | 'closed' | 'cool' | 'still';
type Drawn = { readonly state: RingState; readonly rest: Rest };

export const cooling = 600;

const steps = {
  none: { next: 'closed', after: motion.relaxed + 60 },
  closed: { next: 'cool', after: 900 },
  cool: { next: 'still', after: cooling + 60 },
} as const satisfies Record<Exclude<Rest, 'still'>, { next: Rest; after: number }>;

function atRest(state: RingState): Drawn {
  return { state, rest: state === 'working' ? 'none' : 'still' };
}

type Options = { readonly draws: boolean; readonly moves: boolean };

export function useDrawnState(state: RingState, { draws, moves }: Options): Drawn {
  const [drawn, setDrawn] = useState<Drawn>(() => atRest(draws && moves ? 'waiting' : state));
  const lags = drawn.state !== state;
  if (lags && !moves) setDrawn(atRest(state));

  useEffect(() => {
    if (!lags) return undefined;
    const frame = requestAnimationFrame(() => setDrawn({ state, rest: 'none' }));
    return () => cancelAnimationFrame(frame);
  }, [lags, state]);

  useEffect(() => {
    if (drawn.state === 'working' || drawn.rest === 'still') return undefined;
    const { next, after } = steps[drawn.rest];
    const timer = setTimeout(() => setDrawn({ state: drawn.state, rest: next }), after);
    return () => clearTimeout(timer);
  }, [drawn]);

  return lags ? { state: drawn.state, rest: 'none' } : drawn;
}
