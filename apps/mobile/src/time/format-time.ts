const second = 1_000;
const minute = 60 * second;
const hour = 60 * minute;
const day = 24 * hour;

const units = [
  { name: 'year', length: 365 * day },
  { name: 'month', length: 30 * day },
  { name: 'day', length: day },
  { name: 'hour', length: hour },
  { name: 'minute', length: minute },
] as const;

function twoDigits(value: number): string {
  return String(value).padStart(2, '0');
}

export function relativeTime(at: string, now: number): string {
  const distance = Date.parse(at) - now;
  const length = Math.abs(distance);
  const unit = units.find((candidate) => length >= candidate.length);
  if (!unit) return distance > 0 ? 'in a moment' : 'just now';
  const count = Math.floor(length / unit.length);
  const amount = `${count} ${unit.name}${count === 1 ? '' : 's'}`;
  return distance > 0 ? `in ${amount}` : `${amount} ago`;
}

export function timeAgo(at: string, now: number): string {
  return relativeTime(at, Math.max(now, Date.parse(at)));
}

export function exactTime(at: string, now: number): string {
  const time = new Date(at);
  const date = `${twoDigits(time.getMonth() + 1)}/${twoDigits(time.getDate())}`;
  const clock = [time.getHours(), time.getMinutes(), time.getSeconds()].map(twoDigits).join(':');
  const sameYear = time.getFullYear() === new Date(now).getFullYear();
  return `${sameYear ? '' : `${time.getFullYear()}/`}${date} - ${clock}`;
}

export function timeInZone(at: string, timeZone: string, now: number): string {
  const time = new Date(at);
  const options = {
    year: time.getFullYear() === new Date(now).getFullYear() ? undefined : 'numeric',
    weekday: 'short',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  } as const;
  try {
    return `${time.toLocaleString(undefined, { ...options, timeZone })} (${timeZone})`;
  } catch {
    return `${time.toLocaleString(undefined, { ...options, timeZone: 'UTC' })} (UTC)`;
  }
}

export function deviceTimeZone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
}
