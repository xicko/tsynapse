import { t } from '@lingui/core/macro';

import { parseClock } from './clock-text';
import { parseDay, shortDay } from './day-text';
import type { Writing } from './typed-value';

export const asDay: Writing = { example: t`26 Dec 2026`, parse: parseDay, shown: shortDay };
export const asClock: Writing = { example: '07:30', parse: parseClock, shown: (time) => time };
export const asHour: Writing = { ...asClock, example: '07:00' };

export const notAnHour = (time: string): string | undefined =>
  time.endsWith(':00') ? undefined : t`Only whole hours, such as 07:00`;

export type DayLimits = {
  readonly earliest?: string | undefined;
  readonly latest?: string | undefined;
};

export function outsideOf({ earliest, latest }: DayLimits) {
  return (day: string): string | undefined => {
    if (earliest && day < earliest) return t`Not before ${{ earliest: shortDay(earliest) }}`;
    if (latest && day > latest) return t`Not after ${{ latest: shortDay(latest) }}`;
    return undefined;
  };
}
