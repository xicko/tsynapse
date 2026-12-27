import { plural, t } from '@lingui/core/macro';
import { parseClock, partsOfClock } from './clock-text';
import { dayInWords, parseDay, shortDay } from './day-text';
import type { Writing } from './typed-value';
import { outsideOf, type DayLimits } from './writings';

export type DateSpan = { readonly first: string; readonly last: string };
export type TimeSpan = { readonly from: string; readonly to: string };

const between = '/';
const betweenDays = /\s+(?:-|to|until)\s+|\s*[–—/]\s*/i;
const betweenTimes = /\s*(?:[-–—/]|to|until)\s*/i;
const aDay = 24 * 60 * 60 * 1000;
const minutesInADay = 24 * 60;
const nextDay = /,.*$|\s+next day$/i;

const inDays = (days: number) => plural(days, { one: '# day', other: '# days' });
const inHours = (hours: number) => plural(hours, { one: '# hour', other: '# hours' });
const inMinutes = (minutes: number) => plural(minutes, { one: '# minute', other: '# minutes' });

function pairOf(value: string): readonly [string, string] {
  const [first = '', second = ''] = value.split(between);
  return [first, second];
}

function parsePair(parts: readonly string[], parse: (part: string) => string | undefined) {
  const [first, second, ...rest] = parts.map(parse);
  return first && second && rest.length === 0 ? `${first}${between}${second}` : undefined;
}

export const dateSpanText = ({ first, last }: DateSpan) => `${first}${between}${last}`;
export const timeSpanText = ({ from, to }: TimeSpan) => `${from}${between}${to}`;

export function dateSpanOf(value: string | undefined): DateSpan | undefined {
  if (!value) return undefined;
  const [first, last] = pairOf(value);
  return { first, last };
}

export function timeSpanOf(value: string | undefined): TimeSpan | undefined {
  if (!value) return undefined;
  const [from, to] = pairOf(value);
  return { from, to };
}

export const asDateSpan: Writing = {
  example: t`26 Dec 2026 – 3 Jan 2027`,
  parse: (text) => parsePair(text.split(betweenDays), parseDay),
  shown: (value) => pairOf(value).map(shortDay).join(' – '),
};

export const asTimeSpan: Writing = {
  example: '22:00 – 07:00',
  parse: (text) => parsePair(text.trim().replace(nextDay, '').split(betweenTimes), parseClock),
  shown: (value) => {
    const [from, to] = pairOf(value);
    return to < from ? t`${from} – ${to}, next day` : `${from} – ${to}`;
  },
};

export function datesInWords(value: string): string {
  const [first, last] = pairOf(value);
  return t`${{ first: dayInWords(first) }} to ${{ last: dayInWords(last) }}`;
}

export function timesInWords(value: string): string {
  const [first, last] = pairOf(value);
  return last < first ? t`${first} to ${last}, next day` : t`${first} to ${last}`;
}

export function howManyDays(value: string): string {
  const [first, last] = pairOf(value).map((day) => Date.parse(`${day}T00:00:00Z`));
  return inDays(Math.round(((last ?? 0) - (first ?? 0)) / aDay) + 1);
}

export function howLong(value: string): string {
  const [from = 0, to = 0] = pairOf(value).map((time) => {
    const { hour = 0, minute = 0 } = partsOfClock(time);
    return hour * 60 + minute;
  });
  const total = (to - from + minutesInADay) % minutesInADay;
  const [hours, minutes] = [Math.floor(total / 60), total % 60];
  const length = [hours > 0 && inHours(hours), minutes > 0 && inMinutes(minutes)]
    .filter(Boolean)
    .join(' ');
  return to < from ? t`${length}, until the next day` : length;
}

export function problemInDates(limits: DayLimits) {
  const outside = outsideOf(limits);
  return (value: string): string | undefined => {
    const [first, last] = pairOf(value);
    if (last < first) return t`The last day is before the first`;
    return outside(first) ?? outside(last);
  };
}

export function problemInTimes(value: string): string | undefined {
  const [from, to] = pairOf(value);
  return from === to ? t`Both times are the same` : undefined;
}
