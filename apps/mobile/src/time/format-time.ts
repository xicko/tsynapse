import { plural, t } from '@lingui/core/macro';
import { dateInWords, shortWeekday, weekdayAndDate } from '@tsynapse/ui/dates/names';

const second = 1_000;
const minute = 60 * second;
const hour = 60 * minute;
const day = 24 * hour;
const nearlyWhole = 1.02;
const daysWithAWeekdayName = 6;

const minutesInWords = (minutes: number) => t`${minutes} min`;

type Unit = {
  readonly length: number;
  readonly span: (count: number) => string;
  readonly ago: (count: number) => string;
  readonly ahead: (count: number) => string;
};

const units: readonly Unit[] = [
  {
    length: 365 * day,
    span: (count) => plural(count, { one: '# year', other: '# years' }),
    ago: (count) => plural(count, { one: '# year ago', other: '# years ago' }),
    ahead: (count) => plural(count, { one: 'in # year', other: 'in # years' }),
  },
  {
    length: 30 * day,
    span: (count) => plural(count, { one: '# month', other: '# months' }),
    ago: (count) => plural(count, { one: '# month ago', other: '# months ago' }),
    ahead: (count) => plural(count, { one: 'in # month', other: 'in # months' }),
  },
  {
    length: day,
    span: (count) => plural(count, { one: '# day', other: '# days' }),
    ago: (count) => plural(count, { one: '# day ago', other: '# days ago' }),
    ahead: (count) => plural(count, { one: 'in # day', other: 'in # days' }),
  },
  {
    length: hour,
    span: (hours) => t`${hours} h`,
    ago: (hours) => t`${hours} h ago`,
    ahead: (hours) => t`in ${hours} h`,
  },
  {
    length: minute,
    span: minutesInWords,
    ago: (minutes) => t`${minutes} min ago`,
    ahead: (minutes) => t`in ${minutes} min`,
  },
];

function twoDigits(value: number): string {
  return String(value).padStart(2, '0');
}

export function clockOf(time: Date): string {
  return `${twoDigits(time.getHours())}:${twoDigits(time.getMinutes())}`;
}

export function dateWithYear(at: string): string {
  const time = new Date(at);
  return dateInWords(time.getDate(), time.getMonth(), time.getFullYear());
}

function dateOf(time: Date, now: number): string {
  const year = time.getFullYear();
  const isThisYear = year === new Date(now).getFullYear();
  return dateInWords(time.getDate(), time.getMonth(), isThisYear ? undefined : year);
}

export function daysBetween(time: Date, now: number): number {
  const today = new Date(now);
  const from = Date.UTC(time.getFullYear(), time.getMonth(), time.getDate());
  const to = Date.UTC(today.getFullYear(), today.getMonth(), today.getDate());
  return Math.round((to - from) / day);
}

export function clockOrDay(at: string, now: number): string {
  const time = new Date(at);
  return daysBetween(time, now) === 0 ? clockOf(time) : dateOf(time, now);
}

export function dayName(at: string, now: number): string {
  const time = new Date(at);
  const past = daysBetween(time, now);
  if (past <= 0) return t`Today`;
  if (past === 1) return t`Yesterday`;
  return weekdayAndDate(shortWeekday(time.getDay()), dateOf(time, now));
}

function inUnits(length: number, words: 'span' | 'ago' | 'ahead'): string | undefined {
  const unit = units.find((candidate) => length >= candidate.length);
  return unit?.[words](Math.floor(length / unit.length));
}

const lengthUntil = (at: string, now: number) => (Date.parse(at) - now) * nearlyWhole;

export function timeAgo(at: string, now: number): string {
  return inUnits(now - Date.parse(at), 'ago') ?? t`just now`;
}

export function spanUntil(at: string, now: number): string {
  return inUnits(lengthUntil(at, now), 'span') ?? t`less than a minute`;
}

export function timeUntil(at: string, now: number): string {
  if (Date.parse(at) <= now) return t`now`;
  return inUnits(lengthUntil(at, now), 'ahead') ?? t`in less than a minute`;
}

export function clockTime(at: string | number, now: number): string {
  const time = new Date(at);
  const past = daysBetween(time, now);
  if (past <= 0) return clockOf(time);
  return `${past <= daysWithAWeekdayName ? shortWeekday(time.getDay()) : dateOf(time, now)} ${clockOf(time)}`;
}

export function sinceTime(at: string, now: number): string {
  const time = new Date(at);
  const clock = clockOf(time);
  return daysBetween(time, now) === 1 ? t`yesterday ${clock}` : clockTime(at, now);
}

export function comingTime(at: string, now: number): string {
  const time = new Date(at);
  if (time.getTime() - now < day) return clockOf(time);
  const isNear = -daysBetween(time, now) <= daysWithAWeekdayName;
  return `${isNear ? shortWeekday(time.getDay()) : dateOf(time, now)} ${clockOf(time)}`;
}

export function untilTime(at: string, now: number): string {
  const time = new Date(at);
  const clock = clockOf(time);
  return daysBetween(time, now) === -1 ? t`tomorrow ${clock}` : comingTime(at, now);
}

export function shortTime(at: string, now: number): string {
  const time = new Date(at);
  const passed = now - time.getTime();
  if (passed < minute) return t`now`;
  if (passed < hour) return minutesInWords(Math.floor(passed / minute));
  return daysBetween(time, now) > daysWithAWeekdayName ? dateOf(time, now) : clockTime(at, now);
}

export function timeInDay(at: string, now: number): string {
  const time = new Date(at);
  return daysBetween(time, now) > 0 ? clockOf(time) : shortTime(at, now);
}

export function fullTime(at: string, now: number): string {
  const time = new Date(at);
  return `${weekdayAndDate(shortWeekday(time.getDay()), dateOf(time, now))}, ${clockOf(time)}`;
}

export function exactTime(at: string, now: number): string {
  return `${fullTime(at, now)}:${twoDigits(new Date(at).getSeconds())}`;
}

export function clockInZone(at: string, timeZone: string): string | undefined {
  try {
    const parts = { hour: '2-digit', minute: '2-digit', hourCycle: 'h23', timeZone } as const;
    return new Date(at).toLocaleTimeString('en-GB', parts);
  } catch {
    return undefined;
  }
}

export function timeHereAndIn(at: string, timeZone: string, now: number): string {
  const there = clockInZone(at, timeZone);
  const here = fullTime(at, now);
  return there === undefined || here.endsWith(there) ? here : t`${here} (${there} in ${timeZone})`;
}

export function timeLeft(until: string, now: number): string | undefined {
  const seconds = Math.ceil((Date.parse(until) - now) / second);
  return seconds <= 0 ? undefined : lengthOf(seconds);
}

function lengthOf(seconds: number): string {
  if (seconds < hour / second) return stopwatch(seconds);
  const allMinutes = Math.floor(seconds / 60);
  const hours = Math.floor(allMinutes / 60);
  const minutes = allMinutes % 60;
  return minutes === 0 ? t`${hours} h` : t`${hours} h ${minutes} min`;
}

export function timeTaken(from: string, until: number): string {
  return lengthOf(Math.max(0, Math.floor((until - Date.parse(from)) / second)));
}

function stopwatch(seconds: number): string {
  return `${Math.floor(seconds / 60)}:${twoDigits(seconds % 60)}`;
}

export function timePassed(since: number, now: number): string {
  return stopwatch(Math.max(0, Math.floor((now - since) / second)));
}

export function deviceTimeZone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
}
