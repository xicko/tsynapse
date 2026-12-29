import { plural, t } from '@lingui/core/macro';
import { shortWeekday } from '@tsynapse/ui/dates/names';

import { formatClock, partsOfClock } from './clock-time';

export const scheduleChoices = [
  { value: 'daily', label: t`Every day` },
  { value: 'weekdays', label: t`Weekdays` },
  { value: 'weekly', label: t`Days of the week` },
  { value: 'monthly', label: t`Every month` },
  { value: 'hourly', label: t`Every hour or more` },
  { value: 'minutes', label: t`Every few minutes` },
  { value: 'custom', label: t`Cron expression` },
] as const;

export const weekdays = [1, 2, 3, 4, 5, 6, 0].map((value) => ({
  value,
  label: shortWeekday(value),
}));

export const hourSteps = [1, 2, 3, 4, 6, 8, 12] as const;
export const minuteSteps = [1, 5, 10, 15, 20, 30] as const;

export type ScheduleChoice = (typeof scheduleChoices)[number]['value'];
export type ScheduleField = 'time' | 'days' | 'dayOfMonth' | 'minute' | 'schedule';

export type ScheduleDraft = {
  readonly choice: ScheduleChoice;
  readonly time: string;
  readonly days: readonly number[];
  readonly dayOfMonth: string;
  readonly everyHours: number;
  readonly minute: string;
  readonly everyMinutes: number;
  readonly expression: string;
};

type ScheduleProblem = { readonly field: ScheduleField; readonly message: string };
type Result = { readonly expression: string } | { readonly problem: ScheduleProblem };

export const defaultSchedule: ScheduleDraft = {
  choice: 'daily',
  time: '09:00',
  days: [1],
  dayOfMonth: '1',
  everyHours: 1,
  minute: '0',
  everyMinutes: 5,
  expression: '',
};

const plainNumber = /^(0|[1-9]\d?)$/;

function wholeNumber(text: string, low: number, high: number): number | undefined {
  const value = Number(text.trim());
  return /^\d{1,2}$/.test(text.trim()) && value >= low && value <= high ? value : undefined;
}

function refuse(field: ScheduleField, message: string): Result {
  return { problem: { field, message } };
}

function atTime(time: string, days: string): Result {
  const clock = partsOfClock(time);
  if (!clock) return refuse('time', t`Choose a time.`);
  return { expression: `${clock.minute} ${clock.hour} ${days}` };
}

function customExpression(typed: string): Result {
  const fields = typed.split(/\s+/).filter(Boolean);
  if (fields.length === 5) return { expression: fields.join(' ') };
  const found = plural(
    { count: fields.length },
    { 0: '', one: 'This one has #.', other: 'This one has #.' },
  );
  const wanted = t`Enter five fields, such as 0 9 * * 1-5.`;
  return refuse('schedule', [wanted, found].filter(Boolean).join(' '));
}

export function toExpression(draft: ScheduleDraft): Result {
  switch (draft.choice) {
    case 'daily':
      return atTime(draft.time, '* * *');
    case 'weekdays':
      return atTime(draft.time, '* * 1-5');
    case 'weekly': {
      if (draft.days.length === 0) return refuse('days', t`Choose at least one day.`);
      return atTime(draft.time, `* * ${[...draft.days].sort((a, b) => a - b).join(',')}`);
    }
    case 'monthly': {
      const day = wholeNumber(draft.dayOfMonth, 1, 31);
      if (day === undefined) return refuse('dayOfMonth', t`Enter a day from 1 to 31.`);
      return atTime(draft.time, `${day} * *`);
    }
    case 'hourly': {
      const minute = wholeNumber(draft.minute, 0, 59);
      if (minute === undefined) return refuse('minute', t`Enter a minute from 0 to 59.`);
      const hours = draft.everyHours === 1 ? '*' : `*/${draft.everyHours}`;
      return { expression: `${minute} ${hours} * * *` };
    }
    case 'minutes': {
      const minutes = draft.everyMinutes === 1 ? '*' : `*/${draft.everyMinutes}`;
      return { expression: `${minutes} * * * *` };
    }
    case 'custom':
      return customExpression(draft.expression);
  }
}

function stepOf(field: string, steps: readonly number[]): number | undefined {
  return steps.find((step) => field === (step === 1 ? '*' : `*/${step}`));
}

function recognise(expression: string): Partial<ScheduleDraft> | undefined {
  const [minute = '', hour = '', day = '', month, weekday = ''] = expression.split(' ');
  if (month !== '*') return undefined;
  if (day === '*' && weekday === '*') {
    const everyMinutes = hour === '*' ? stepOf(minute, minuteSteps) : undefined;
    if (everyMinutes) return { choice: 'minutes', everyMinutes };
    const everyHours = stepOf(hour, hourSteps);
    if (everyHours) return { choice: 'hourly', everyHours, minute };
  }
  if (!plainNumber.test(minute) || !plainNumber.test(hour)) return undefined;
  const time = formatClock({ hour: Number(hour), minute: Number(minute) });
  if (weekday === '*') {
    return day === '*' ? { choice: 'daily', time } : { choice: 'monthly', time, dayOfMonth: day };
  }
  if (day !== '*') return undefined;
  if (weekday === '1-5') return { choice: 'weekdays', time };
  const chosen = weekday.split(',');
  const days = weekdays.map(({ value }) => value).filter((day) => chosen.includes(String(day)));
  return { choice: 'weekly', time, days };
}

export function toDraft(expression: string): ScheduleDraft {
  const draft = { ...defaultSchedule, ...recognise(expression), expression };
  const result = toExpression(draft);
  const same = 'expression' in result && result.expression === expression;
  return same ? draft : { ...defaultSchedule, choice: 'custom', expression };
}

function everyFewHours(hours: number, minute: string): string {
  return minute === '0'
    ? plural(hours, { 1: 'Every hour', one: 'Every # hour', other: 'Every # hours' })
    : plural(hours, {
        1: `Every hour at minute ${minute}`,
        one: `Every # hour at minute ${minute}`,
        other: `Every # hours at minute ${minute}`,
      });
}

function everyFewMinutes(minutes: number): string {
  return plural(minutes, { 1: 'Every minute', one: 'Every # minute', other: 'Every # minutes' });
}

export function describePause(seconds: number): string {
  const minutes = Math.round(seconds / 60);
  return minutes % 60 === 0 ? everyFewHours(minutes / 60, '0') : everyFewMinutes(minutes);
}

export function describeSchedule(expression: string): string {
  const draft = toDraft(expression);
  const { time, dayOfMonth } = draft;
  switch (draft.choice) {
    case 'daily':
      return t`Every day at ${time}`;
    case 'weekdays':
      return t`Weekdays at ${time}`;
    case 'weekly': {
      const chosen = weekdays.filter(({ value }) => draft.days.includes(value));
      const days = chosen.map(({ label }) => label).join(', ');
      return t`${days} at ${time}`;
    }
    case 'monthly':
      return t`Day ${dayOfMonth} of every month at ${time}`;
    case 'hourly':
      return everyFewHours(draft.everyHours, draft.minute);
    case 'minutes':
      return everyFewMinutes(draft.everyMinutes);
    case 'custom':
      return t`Cron ${expression}`;
  }
}
