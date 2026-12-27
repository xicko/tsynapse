import { t } from '@lingui/core/macro';
const minute = 60_000;

const periods = {
  hour: {
    label: t`Hour`,
    shown: (what: string) => t`${what} in the last hour`,
    unknown: t`Nothing is known of the last hour.`,
    minutes: 60,
    step: 1,
  },
  day: {
    label: t`Day`,
    shown: (what: string) => t`${what} in the last day`,
    unknown: t`Nothing is known of the last day.`,
    minutes: 1_440,
    step: 5,
  },
  week: {
    label: t`7 days`,
    shown: (what: string) => t`${what} in the last 7 days`,
    unknown: t`Nothing is known of the last 7 days.`,
    minutes: 10_080,
    step: 30,
  },
} as const;

export type Period = keyof typeof periods;

export const allPeriods: readonly Period[] = ['hour', 'day', 'week'];

export const choicesOf = (offered: readonly Period[]) =>
  offered.map((value) => ({ value, label: periods[value].label }));

export const shownIn = (what: string, period: Period) => periods[period].shown(what);
export const unknownIn = (period: Period) => periods[period].unknown;

export function askedFor(period: Period) {
  const { minutes, step } = periods[period];
  return { minutes, step };
}

export const stepOf = (period: Period): number => periods[period].step * minute;
