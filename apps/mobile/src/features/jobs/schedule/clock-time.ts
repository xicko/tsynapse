type ClockTime = { readonly hour: number; readonly minute: number };

const hoursPerHalfDay = 12;

export function parseClock(text: string): ClockTime | undefined {
  const [, hourText, minuteText = '0', half] =
    /^(\d{1,2})(?:[:.h]?(\d{2}))?\s*(am|pm)?$/i.exec(text.trim()) ?? [];
  if (hourText === undefined) return undefined;
  const typedHour = Number(hourText);
  const minute = Number(minuteText);
  if (minute > 59) return undefined;
  if (!half) return typedHour > 23 ? undefined : { hour: typedHour, minute };
  if (typedHour < 1 || typedHour > hoursPerHalfDay) return undefined;
  const afternoon = half.toLowerCase() === 'pm';
  return { hour: (typedHour % hoursPerHalfDay) + (afternoon ? hoursPerHalfDay : 0), minute };
}

export function formatClock({ hour, minute }: ClockTime): string {
  return [hour, minute].map((part) => String(part).padStart(2, '0')).join(':');
}
