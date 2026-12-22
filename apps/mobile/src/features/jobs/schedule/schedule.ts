import { formatClock, parseClock } from './clock-time';

export const scheduleChoices = [
  { value: 'daily', label: 'Every day' },
  { value: 'weekdays', label: 'Weekdays' },
  { value: 'weekly', label: 'Days of the week' },
  { value: 'monthly', label: 'Every month' },
  { value: 'hourly', label: 'Every hour or more' },
  { value: 'minutes', label: 'Every few minutes' },
  { value: 'custom', label: 'Cron expression' },
] as const;

export const weekdays = [
  { value: 1, label: 'Mon' },
  { value: 2, label: 'Tue' },
  { value: 3, label: 'Wed' },
  { value: 4, label: 'Thu' },
  { value: 5, label: 'Fri' },
  { value: 6, label: 'Sat' },
  { value: 0, label: 'Sun' },
] as const;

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

export type ScheduleProblem = { readonly field: ScheduleField; readonly message: string };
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
  const clock = parseClock(time);
  if (!clock) return refuse('time', 'Enter a time, such as 09:00.');
  return { expression: `${clock.minute} ${clock.hour} ${days}` };
}

function customExpression(typed: string): Result {
  const fields = typed.split(/\s+/).filter(Boolean);
  if (fields.length === 5) return { expression: fields.join(' ') };
  const found = fields.length === 0 ? '' : ` This one has ${fields.length}.`;
  return refuse('schedule', `Enter five fields, such as 0 9 * * 1-5.${found}`);
}

export function toExpression(draft: ScheduleDraft): Result {
  switch (draft.choice) {
    case 'daily':
      return atTime(draft.time, '* * *');
    case 'weekdays':
      return atTime(draft.time, '* * 1-5');
    case 'weekly': {
      if (draft.days.length === 0) return refuse('days', 'Choose at least one day.');
      return atTime(draft.time, `* * ${[...draft.days].sort((a, b) => a - b).join(',')}`);
    }
    case 'monthly': {
      const day = wholeNumber(draft.dayOfMonth, 1, 31);
      if (day === undefined) return refuse('dayOfMonth', 'Enter a day from 1 to 31.');
      return atTime(draft.time, `${day} * *`);
    }
    case 'hourly': {
      const minute = wholeNumber(draft.minute, 0, 59);
      if (minute === undefined) return refuse('minute', 'Enter a minute from 0 to 59.');
      const hours = draft.everyHours === 1 ? '*' : `*/${draft.everyHours}`;
      return { expression: `${minute} ${hours} * * *` };
    }
    case 'minutes':
      return {
        expression: `${draft.everyMinutes === 1 ? '*' : `*/${draft.everyMinutes}`} * * * *`,
      };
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

function every(count: number, unit: string): string {
  return count === 1 ? `Every ${unit}` : `Every ${count} ${unit}s`;
}

export function describeSchedule(expression: string): string {
  const draft = toDraft(expression);
  switch (draft.choice) {
    case 'daily':
      return `Every day at ${draft.time}`;
    case 'weekdays':
      return `Weekdays at ${draft.time}`;
    case 'weekly': {
      const names = weekdays.filter(({ value }) => draft.days.includes(value));
      return `${names.map(({ label }) => label).join(', ')} at ${draft.time}`;
    }
    case 'monthly':
      return `Day ${draft.dayOfMonth} of every month at ${draft.time}`;
    case 'hourly': {
      const past = draft.minute === '0' ? '' : ` at minute ${draft.minute}`;
      return `${every(draft.everyHours, 'hour')}${past}`;
    }
    case 'minutes':
      return every(draft.everyMinutes, 'minute');
    case 'custom':
      return `Cron ${expression}`;
  }
}
