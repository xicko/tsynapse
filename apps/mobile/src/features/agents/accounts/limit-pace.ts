import type { AgentAccountLimit } from '@tsynapse/api';

import { comingTime, spanUntil } from '@/time/format-time';

import { ageShown } from './limit-words';

const full = 100;
const leastUsed = 5;
const leastPassed = 0.1;
const leastEarly = 0.05;

type Measured = { readonly measuredAt: string; readonly now: number };

export function emptyAt(limit: Readonly<AgentAccountLimit>, measuredAt: string) {
  const { used, resetsAt, windowMinutes = 0 } = limit;
  if (resetsAt === undefined || windowMinutes === 0 || used < leastUsed || used >= full) return;
  const length = windowMinutes * 60_000;
  const reset = Date.parse(resetsAt);
  const passed = Date.parse(measuredAt) - (reset - length);
  if (passed < length * leastPassed || passed >= length) return;
  const empty = reset - length + (passed * full) / used;
  return reset - empty < length * leastEarly ? undefined : new Date(empty).toISOString();
}

export function paceShown(limit: Readonly<AgentAccountLimit>, { measuredAt, now }: Measured) {
  const empty = emptyAt(limit, measuredAt);
  if (!empty || !limit.resetsAt || Date.parse(empty) <= now || ageShown(measuredAt, now).isOld) {
    return undefined;
  }
  const early = spanUntil(limit.resetsAt, Date.parse(empty));
  return `At this speed it is used up about ${comingTime(empty, now)}, ${early} before that`;
}
