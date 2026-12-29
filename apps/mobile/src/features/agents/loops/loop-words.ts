import { plural, t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';

import { describePause, describeSchedule } from '@/features/jobs/schedule/schedule';
import { comingTime } from '@/time/format-time';

export type Loop = NonNullable<AgentSession['loops']>[number];

const repeats = ({ schedule, everySeconds, pacesItself }: Loop) =>
  Boolean(schedule ?? everySeconds ?? pacesItself);

export function howOften({ schedule, everySeconds, pacesItself }: Loop): string {
  if (schedule) return describeSchedule(schedule);
  if (everySeconds) return describePause(everySeconds);
  return pacesItself ? t`The agent chooses when` : t`Once`;
}

export function whenNext({ nextAt }: Loop, now: number): string {
  if (!nextAt) return t`runs now`;
  if (Date.parse(nextAt) <= now) return t`due now`;
  return t`next at ${{ comingTime: comingTime(nextAt, now) }}`;
}

export function nextRound([first]: readonly Loop[], now: number): string | undefined {
  if (!first?.nextAt || Date.parse(first.nextAt) <= now) return undefined;
  return t`Next round at ${{ comingTime: comingTime(first.nextAt, now) }}`;
}

export function loopsInShort(loops: readonly Loop[]): string {
  const [first] = loops;
  if (loops.length === 1 && first && !repeats(first)) return t`Scheduled prompt`;
  return plural(loops.length, { one: 'Loop', other: '# loops' });
}
