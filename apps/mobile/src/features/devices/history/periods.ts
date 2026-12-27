const minute = 60_000;

const periods = {
  hour: { label: 'Hour', said: 'the last hour', minutes: 60, step: 1 },
  day: { label: 'Day', said: 'the last day', minutes: 1_440, step: 5 },
  week: { label: '7 days', said: 'the last 7 days', minutes: 10_080, step: 30 },
} as const;

export type Period = keyof typeof periods;

export const allPeriods: readonly Period[] = ['hour', 'day', 'week'];

export const choicesOf = (offered: readonly Period[]) =>
  offered.map((value) => ({ value, label: periods[value].label }));

export const saidOf = (period: Period): string => periods[period].said;

export function askedFor(period: Period) {
  const { minutes, step } = periods[period];
  return { minutes, step };
}

export const stepOf = (period: Period): number => periods[period].step * minute;
