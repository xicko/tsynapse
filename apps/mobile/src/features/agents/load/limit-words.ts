import { t } from '@lingui/core/macro';
import type { HeldLimit } from '@tsynapse/api';

import { inOneLine } from '@/features/devices/names';

export const paused = 0;
export const unlimited = 100;
export const limitStep = 5;

export function limitShown(percent: number): string {
  if (percent <= paused) return t`Paused`;
  return percent >= unlimited ? t`No limit` : `${percent}%`;
}

export function pausedWords(goingOn: readonly string[]): string {
  return goingOn.length === 0
    ? t`All agents are paused`
    : t`Agents are paused, but not on ${{ inOneLine: inOneLine(goingOn) }}`;
}

type Limit = { readonly percent: number; readonly held: HeldLimit; readonly isAutomatic: boolean };

export function automaticWords({ percent, held, isAutomatic }: Limit): string | undefined {
  if (!isAutomatic || percent <= paused) return undefined;
  return held.inUse ? t`Automatic, while you work here` : t`Automatic`;
}
