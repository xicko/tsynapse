import { t } from '@lingui/core/macro';
import type { AgentAccountLimit } from '@tsynapse/api';

import { comingTime, spanUntil } from '@/time/format-time';

import { ageShown } from './limit-words';

const full = 100;
const leastUsed = 5;
const leastPassed = 0.1;
const leastEarly = 0.05;
const minute = 60_000;
const day = 24 * 60 * minute;

type Measured = { readonly measuredAt: string; readonly now: number };

export function emptyAt(limit: Readonly<AgentAccountLimit>, measuredAt: string) {
  const { used, resetsAt, windowMinutes = 0 } = limit;
  if (resetsAt === undefined || windowMinutes === 0 || used < leastUsed || used >= full) return;
  const length = windowMinutes * minute;
  const reset = Date.parse(resetsAt);
  const passed = Date.parse(measuredAt) - (reset - length);
  if (passed < length * leastPassed || passed >= length) return;
  const empty = reset - length + (passed * full) / used;
  if (reset - empty < length * leastEarly) return;
  const step = length > day ? 60 * minute : 5 * minute;
  return new Date(Math.round(empty / step) * step).toISOString();
}

export function paceShown(limit: Readonly<AgentAccountLimit>, { measuredAt, now }: Measured) {
  const empty = emptyAt(limit, measuredAt);
  if (!empty || !limit.resetsAt || Date.parse(empty) <= now || ageShown(measuredAt, now).isOld) {
    return undefined;
  }
  const early = spanUntil(limit.resetsAt, Date.parse(empty));
  return t`At this speed it ends ${{ comingTime: comingTime(empty, now) }}, ${early} early`;
}
