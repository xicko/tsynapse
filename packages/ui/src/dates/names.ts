import { t } from '@lingui/core/macro';

export const monthNames: readonly string[] = [
  t`January`,
  t`February`,
  t`March`,
  t`April`,
  t`May`,
  t`June`,
  t`July`,
  t`August`,
  t`September`,
  t`October`,
  t`November`,
  t`December`,
];

export const shortMonths: readonly string[] = [
  t`Jan`,
  t`Feb`,
  t`Mar`,
  t`Apr`,
  t`May`,
  t`Jun`,
  t`Jul`,
  t`Aug`,
  t`Sep`,
  t`Oct`,
  t`Nov`,
  t`Dec`,
];

export const weekdayNames: readonly string[] = [
  t`Sunday`,
  t`Monday`,
  t`Tuesday`,
  t`Wednesday`,
  t`Thursday`,
  t`Friday`,
  t`Saturday`,
];

const shortWeekdays: readonly string[] = [t`Sun`, t`Mon`, t`Tue`, t`Wed`, t`Thu`, t`Fri`, t`Sat`];

export const shortWeekday = (weekday: number): string => shortWeekdays[weekday] ?? '';

export function dateInWords(date: number, monthIndex: number, year?: number): string {
  const month = shortMonths[monthIndex] ?? '';
  return year === undefined ? t`${date} ${month}` : t`${date} ${month} ${year}`;
}

export const weekdayAndDate = (weekday: string, date: string): string => t`${weekday} ${date}`;

export const monthAndYear = (month: string, year: number): string => t`${month} ${year}`;
