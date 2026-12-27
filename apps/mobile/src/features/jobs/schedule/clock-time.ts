type ClockTime = { readonly hour: number; readonly minute: number };

export function partsOfClock(time: string): ClockTime | undefined {
  const [, hour, minute] = /^([01]\d|2[0-3]):([0-5]\d)$/.exec(time) ?? [];
  return hour === undefined ? undefined : { hour: Number(hour), minute: Number(minute) };
}

export function formatClock({ hour, minute }: ClockTime): string {
  return [hour, minute].map((part) => String(part).padStart(2, '0')).join(':');
}
