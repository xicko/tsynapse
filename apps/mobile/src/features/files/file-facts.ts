import type { File as HubFile } from '@tsynapse/api';

const second = 1_000;
const minute = 60 * second;
const hour = 60 * minute;
const day = 24 * hour;

const spans = [
  { name: 'year', length: 365 * day },
  { name: 'month', length: 30 * day },
  { name: 'day', length: day },
  { name: 'hour', length: hour },
  { name: 'minute', length: minute },
] as const;

const sizeUnits = ['B', 'KB', 'MB', 'GB', 'TB'] as const;

export function formatBytes(bytes: number): string {
  let unit = 0;
  let amount = Math.max(0, bytes);
  while (Math.round(amount * 100) / 100 >= 1024 && unit < sizeUnits.length - 1) {
    amount /= 1024;
    unit += 1;
  }
  return `${Math.round(amount * 100) / 100} ${sizeUnits[unit] ?? 'B'}`;
}

export function spanBetween(from: number, to: number): string {
  const length = Math.abs(to - from);
  const span = spans.find((candidate) => length >= candidate.length);
  if (!span) return 'less than a minute';
  const count = Math.floor(length / span.length);
  return `${count} ${span.name}${count === 1 ? '' : 's'}`;
}

export function timeAgo(at: string, now: number): string {
  const time = Date.parse(at);
  return now - time < minute ? 'just now' : `${spanBetween(time, now)} ago`;
}

export function timeUntil(at: string, now: number): string {
  const time = Date.parse(at);
  return time <= now ? 'now' : `in ${spanBetween(now, time)}`;
}

export function expiryOf({ expiresAt }: Pick<HubFile, 'expiresAt'>, now: number) {
  return expiresAt && `Expires ${timeUntil(expiresAt, now)}`;
}

const twoDigits = (value: number) => String(value).padStart(2, '0');

export function exactTime(at: string, now: number): string {
  const time = new Date(at);
  const date = `${twoDigits(time.getMonth() + 1)}/${twoDigits(time.getDate())}`;
  const clock = [time.getHours(), time.getMinutes(), time.getSeconds()].map(twoDigits).join(':');
  const sameYear = time.getFullYear() === new Date(now).getFullYear();
  return `${sameYear ? '' : `${time.getFullYear()}/`}${date} - ${clock}`;
}

export function percentOf(done: number, total: number): number {
  if (total <= 0) return 0;
  return Math.min(100, Math.floor((done / total) * 100));
}
