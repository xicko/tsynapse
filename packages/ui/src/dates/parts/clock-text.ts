const hoursInHalfADay = 12;
const lastHour = 23;
export const lastMinute = 59;
const typedClock = /^(\d{1,2})(?:[:.h]?(\d{2}))?\s*(am|pm)?$/i;

export type Clock = { readonly hour: number; readonly minute: number };

export const twoDigits = (value: number): string => String(value).padStart(2, '0');

export function clockText({ hour, minute }: Clock): string {
  return `${twoDigits(hour)}:${twoDigits(minute)}`;
}

export function parseClock(text: string): string | undefined {
  const [, typedHour, typedMinute = '0', half] = typedClock.exec(text.trim()) ?? [];
  const hour = Number(typedHour ?? Number.NaN);
  const minute = Number(typedMinute);
  if (Number.isNaN(hour) || minute > lastMinute) return undefined;
  if (!half) return hour > lastHour ? undefined : clockText({ hour, minute });
  if (hour < 1 || hour > hoursInHalfADay) return undefined;
  const isAfternoon = half.toLowerCase() === 'pm';
  return clockText({
    hour: (hour % hoursInHalfADay) + (isAfternoon ? hoursInHalfADay : 0),
    minute,
  });
}

export function partsOfClock(time: string | undefined): Partial<Clock> {
  const [hour, minute] = (time ?? '').split(':').map(Number);
  return time && hour !== undefined && minute !== undefined ? { hour, minute } : {};
}
