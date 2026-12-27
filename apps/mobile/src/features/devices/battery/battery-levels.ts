import { t } from '@lingui/core/macro';
import type { BatteryHistory, BatteryMoment } from '@tsynapse/api';

const minute = 60_000;
const silentFor = 3 * 60 * minute;
const wholePercent = 100;

export type Moment = Pick<BatteryMoment, 'level' | 'charging'> & { readonly at: number };

export const momentsOf = ({ items }: BatteryHistory): readonly Moment[] =>
  items.map(({ at, level, charging }) => ({ at: Date.parse(at), level, charging }));

export const wasSilent = (before: Moment, after: Moment) => after.at - before.at > silentFor;

type Point = { readonly at: number; readonly value: number | undefined };

export function levelsOf(history: BatteryHistory, minutes: number) {
  const until = Date.parse(history.until);
  const from = until - minutes * minute;
  const using: Point[] = [];
  const charging: Point[] = [];
  let before: Moment | undefined;
  for (const now of momentsOf(history)) {
    if (now.at < from) continue;
    if (before && before.charging !== now.charging) {
      const ended = before.charging ? charging : using;
      if (!wasSilent(before, now)) ended.push({ at: now.at - 1, value: now.level });
      ended.push({ at: now.at, value: undefined });
    }
    (now.charging ? charging : using).push({ at: now.at, value: now.level });
    before = now;
  }
  return {
    lines: [
      { name: t`On battery`, points: using },
      { name: t`Charging`, points: charging },
    ],
    from,
    until,
    low: 0,
    high: wholePercent,
    longestStep: silentFor,
  };
}
