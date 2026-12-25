import type { AgentTokens, ProjectTokenUse } from '@tsynapse/api';

import { sinceTime } from '@/time/format-time';

import { inThousands } from '../steering/room';

export function usedOf({ input, cacheWrite, output }: AgentTokens): number {
  return input + cacheWrite + output;
}

export const exactly = (count: number): string => count.toLocaleString('en');

export const tokensShown = (tokens: AgentTokens): string => `${inThousands(usedOf(tokens))} tokens`;

function usedShown({ today, week }: ProjectTokenUse, inWeek: string): string {
  const isUsedToday = usedOf(today) > 0;
  const isUsedInWeek = week !== undefined && usedOf(week) > 0;
  if (!isUsedToday) return isUsedInWeek ? `${tokensShown(week)} ${inWeek}` : '';
  const inDay = `${tokensShown(today)} today`;
  return isUsedInWeek ? `${inDay} · ${inThousands(usedOf(week))} ${inWeek}` : inDay;
}

export const usedInShort = (use: ProjectTokenUse): string => usedShown(use, 'this week');

export function usedInFull(use: ProjectTokenUse, now: number): string {
  return usedShown(use, use.weekBegan ? `since ${sinceTime(use.weekBegan, now)}` : 'this week');
}

export function uncountedShown(
  { uncounted }: ProjectTokenUse,
  nameOf: (nodeId: string) => string,
): string {
  return uncounted.length > 0 ? `Tokens of ${uncounted.map(nameOf).join(', ')} may be missing` : '';
}
