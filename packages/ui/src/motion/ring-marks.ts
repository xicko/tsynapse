import { oneOff } from '../theme/one-off';

export type RingState = 'waiting' | 'working' | 'done' | 'failed' | 'stopped';

export const canvas = 16;
export const line = oneOff(1.75, 'a part of the drawing on its canvas of 16');
export const radius = oneOff(6.6, 'a part of the drawing on its canvas of 16');
export const around = 2 * Math.PI * radius;
export const openShare = 0.26;
export const oneTurn = 1_330;

type Mark = { readonly path: string; readonly length: number };

export const marks = {
  done: { path: 'M5 8.3 7.1 10.3 11 6', length: 8.72 },
  failed: { path: 'M5.8 5.8 10.2 10.2M10.2 5.8 5.8 10.2', length: 6.24 },
  stopped: { path: 'M6.3 6.3H9.7V9.7H6.3Z', length: 13.6 },
} as const satisfies Record<string, Mark>;

export type MarkName = keyof typeof marks;

export function markOf(state: RingState): MarkName | undefined {
  return state === 'waiting' || state === 'working' ? undefined : state;
}
