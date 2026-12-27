import { shortMonth, shortWeekday } from '@tsynapse/ui/dates/names';

const second = 1_000;
const minute = 60 * second;
const hour = 60 * minute;
const day = 24 * hour;
const nearlyWhole = 1.02;
const daysWithAWeekdayName = 6;

const units = [
  { one: 'year', many: 'years', length: 365 * day },
  { one: 'month', many: 'months', length: 30 * day },
  { one: 'day', many: 'days', length: day },
  { one: 'h', many: 'h', length: hour },
  { one: 'min', many: 'min', length: minute },
] as const;

function twoDigits(value: number): string {
  return String(value).padStart(2, '0');
}

export function clockOf(time: Date): string {
  return `${twoDigits(time.getHours())}:${twoDigits(time.getMinutes())}`;
}

function dateAndMonth(time: Date): string {
  return `${time.getDate()} ${shortMonth(time.getMonth())}`;
}

export function dateWithYear(at: string): string {
  const time = new Date(at);
  return `${dateAndMonth(time)} ${time.getFullYear()}`;
}

function dateOf(time: Date, now: number): string {
  const isThisYear = time.getFullYear() === new Date(now).getFullYear();
  return isThisYear ? dateAndMonth(time) : `${dateAndMonth(time)} ${time.getFullYear()}`;
}

export function daysBetween(time: Date, now: number): number {
  const today = new Date(now);
  const from = Date.UTC(time.getFullYear(), time.getMonth(), time.getDate());
  const to = Date.UTC(today.getFullYear(), today.getMonth(), today.getDate());
  return Math.round((to - from) / day);
}

export function dayName(at: string, now: number): string {
  const time = new Date(at);
  const past = daysBetween(time, now);
  if (past <= 0) return 'Today';
  if (past === 1) return 'Yesterday';
  return `${shortWeekday(time.getDay())} ${dateOf(time, now)}`;
}

function timeSpan(length: number): string | undefined {
  const unit = units.find((candidate) => length >= candidate.length);
  if (!unit) return undefined;
  const count = Math.floor(length / unit.length);
  return `${count} ${count === 1 ? unit.one : unit.many}`;
}

export function timeAgo(at: string, now: number): string {
  const span = timeSpan(now - Date.parse(at));
  return span ? `${span} ago` : 'just now';
}

export function spanUntil(at: string, now: number): string {
  return timeSpan((Date.parse(at) - now) * nearlyWhole) ?? 'less than a minute';
}

export function timeUntil(at: string, now: number): string {
  return Date.parse(at) <= now ? 'now' : `in ${spanUntil(at, now)}`;
}

export function clockTime(at: string | number, now: number): string {
  const time = new Date(at);
  const past = daysBetween(time, now);
  if (past <= 0) return clockOf(time);
  return `${past <= daysWithAWeekdayName ? shortWeekday(time.getDay()) : dateOf(time, now)} ${clockOf(time)}`;
}

export function sinceTime(at: string, now: number): string {
  const time = new Date(at);
  return daysBetween(time, now) === 1 ? `yesterday ${clockOf(time)}` : clockTime(at, now);
}

export function comingTime(at: string, now: number): string {
  const time = new Date(at);
  if (time.getTime() - now < day) return clockOf(time);
  const isNear = -daysBetween(time, now) <= daysWithAWeekdayName;
  return `${isNear ? shortWeekday(time.getDay()) : dateOf(time, now)} ${clockOf(time)}`;
}

export function untilTime(at: string, now: number): string {
  const time = new Date(at);
  return daysBetween(time, now) === -1 ? `tomorrow ${clockOf(time)}` : comingTime(at, now);
}

export function shortTime(at: string, now: number): string {
  const time = new Date(at);
  const passed = now - time.getTime();
  if (passed < minute) return 'now';
  if (passed < hour) return `${Math.floor(passed / minute)} min`;
  return daysBetween(time, now) > daysWithAWeekdayName ? dateOf(time, now) : clockTime(at, now);
}

export function timeInDay(at: string, now: number): string {
  const time = new Date(at);
  return daysBetween(time, now) > 0 ? clockOf(time) : shortTime(at, now);
}

export function fullTime(at: string, now: number): string {
  const time = new Date(at);
  return `${shortWeekday(time.getDay())} ${dateOf(time, now)}, ${clockOf(time)}`;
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
  return there === undefined || here.endsWith(there) ? here : `${here} (${there} in ${timeZone})`;
}

export function timeLeft(until: string, now: number): string | undefined {
  const seconds = Math.ceil((Date.parse(until) - now) / second);
  return seconds <= 0 ? undefined : lengthOf(seconds);
}

function lengthOf(seconds: number): string {
  if (seconds < hour / second) return stopwatch(seconds);
  const minutes = Math.floor(seconds / 60);
  return [`${Math.floor(minutes / 60)} h`, minutes % 60 ? `${minutes % 60} min` : '']
    .filter(Boolean)
    .join(' ');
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
