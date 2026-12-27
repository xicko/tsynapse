import { parseClock } from './clock-text';
import { parseDay, shortDay } from './day-text';
import type { Writing } from './typed-value';

export const asDay: Writing = { example: '26 Dec 2026', parse: parseDay, shown: shortDay };
export const asClock: Writing = { example: '07:30', parse: parseClock, shown: (time) => time };
export const asHour: Writing = { ...asClock, example: '07:00' };

export const notAnHour = (time: string): string | undefined =>
  time.endsWith(':00') ? undefined : 'Only whole hours, such as 07:00';

export type DayLimits = {
  readonly earliest?: string | undefined;
  readonly latest?: string | undefined;
};

export function outsideOf({ earliest, latest }: DayLimits) {
  return (day: string): string | undefined => {
    if (earliest && day < earliest) return `Not before ${shortDay(earliest)}`;
    if (latest && day > latest) return `Not after ${shortDay(latest)}`;
    return undefined;
  };
}
