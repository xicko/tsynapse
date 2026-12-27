import { t } from '@lingui/core/macro';
import type { AgentTokens, ProjectTokenUse } from '@tsynapse/api';

import { sinceTime } from '@/time/format-time';

import { inThousands } from '../steering/room';

export function usedOf({ input, cacheWrite, output }: AgentTokens): number {
  return input + cacheWrite + output;
}

export const exactly = (count: number): string => count.toLocaleString('en');

export function tokensShown(tokens: AgentTokens): string {
  const used = inThousands(usedOf(tokens));
  return t`${used} tokens`;
}

const thisWeek = (used: string): string => t`${used} this week`;

function usedShown({ today, week }: ProjectTokenUse, inWeek: (used: string) => string): string {
  const isUsedToday = usedOf(today) > 0;
  const isUsedInWeek = week !== undefined && usedOf(week) > 0;
  if (!isUsedToday) return isUsedInWeek ? inWeek(tokensShown(week)) : '';
  const used = tokensShown(today);
  const inDay = t`${used} today`;
  return isUsedInWeek ? `${inDay} · ${inWeek(inThousands(usedOf(week)))}` : inDay;
}

export const usedInShort = (use: ProjectTokenUse): string => usedShown(use, thisWeek);

export function usedInFull(use: ProjectTokenUse, now: number): string {
  if (!use.weekBegan) return usedShown(use, thisWeek);
  const began = sinceTime(use.weekBegan, now);
  return usedShown(use, (used) => t`${used} since ${began}`);
}

export function uncountedShown(
  { uncounted }: ProjectTokenUse,
  nameOf: (nodeId: string) => string,
): string {
  const names = uncounted.map(nameOf).join(', ');
  return names ? t`Tokens of ${names} may be missing` : '';
}
