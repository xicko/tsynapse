import { t } from '@lingui/core/macro';
import type { AgentTokens, ProjectTokenUse } from '@tsynapse/api';

import { daysBetween, sinceTime } from '@/time/format-time';

import { inThousands } from '../steering/room';

export function usedOf({ input, cacheWrite, output }: AgentTokens): number {
  return input + cacheWrite + output;
}

export const exactly = (count: number): string => count.toLocaleString('en');

export function tokensShown(tokens: AgentTokens): string {
  const used = inThousands(usedOf(tokens));
  return t`${used} tokens`;
}

const sinceReset = (used: string): string => t`${used} since the weekly limit reset`;

function beganToday({ today, week, weekBegan }: ProjectTokenUse, now: number): boolean {
  if (weekBegan && daysBetween(new Date(weekBegan), now) <= 0) return true;
  return week !== undefined && usedOf(week) <= usedOf(today);
}

function usedShown(
  use: ProjectTokenUse,
  now: number,
  inWeek: (used: string) => string = sinceReset,
): string {
  const { today, week } = use;
  const isUsedToday = usedOf(today) > 0;
  const isUsedInWeek = week !== undefined && usedOf(week) > 0 && !beganToday(use, now);
  if (!isUsedToday) return isUsedInWeek ? inWeek(tokensShown(week)) : '';
  const used = tokensShown(today);
  const inDay = t`${used} today`;
  return isUsedInWeek ? `${inDay} · ${inWeek(inThousands(usedOf(week)))}` : inDay;
}

export const usedInShort = (use: ProjectTokenUse, now: number): string => usedShown(use, now);

export function usedInFull(use: ProjectTokenUse, now: number): string {
  if (!use.weekBegan) return usedShown(use, now);
  const began = sinceTime(use.weekBegan, now);
  return usedShown(use, now, (used) => t`${used} since ${began}`);
}

export function uncountedShown(
  { uncounted }: ProjectTokenUse,
  nameOf: (nodeId: string) => string,
): string {
  const names = uncounted.map(nameOf).join(', ');
  return names ? t`Tokens of ${names} may be missing` : '';
}
