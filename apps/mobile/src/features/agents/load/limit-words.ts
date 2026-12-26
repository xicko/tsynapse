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

function meaning({ percent, held, isAutomatic }: Limit): string {
  if (percent <= paused) {
    return 'Agents stand still here and nothing is ended. Raise it, and they go on where they were.';
  }
  if (isAutomatic) {
    return held.inUse
      ? 'Automatic: this leaves room while somebody uses this computer. Otherwise there is no limit.'
      : 'Automatic: nobody uses this computer now. While somebody does, agents leave room.';
  }
  return percent >= unlimited
    ? 'Agents take what is free. What you do on this computer goes first.'
    : 'For all agents here together. Projects that work at the same time share it evenly.';
}

export function limitMeaning(limit: Limit): string {
  const isRough = limit.held.approximate && limit.percent > paused && limit.percent < unlimited;
  return isRough
    ? `${meaning(limit)} It is approximate: this system has no exact limit, so agents work in short turns.`
    : meaning(limit);
}
