import type { HeldLimit } from '@tsynapse/api';

import { inOneLine } from '@/features/devices/names';

export const paused = 0;
export const unlimited = 100;
export const limitStep = 5;

export function limitShown(percent: number): string {
  if (percent <= paused) return 'Paused';
  return percent >= unlimited ? 'No limit' : `${percent}%`;
}

export function pausedWords(goingOn: readonly string[]): string {
  return goingOn.length === 0
    ? 'All agents are paused'
    : `Agents are paused, but not on ${inOneLine(goingOn)}`;
}

type Limit = { readonly percent: number; readonly held: HeldLimit; readonly isAutomatic: boolean };

export function automaticWords({ percent, held, isAutomatic }: Limit): string | undefined {
  if (!isAutomatic || percent <= paused) return undefined;
  return held.inUse ? 'Automatic, while you work here' : 'Automatic';
}
