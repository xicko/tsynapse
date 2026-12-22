import {
  defaultSchedule,
  describeSchedule,
  hourSteps,
  minuteSteps,
  toDraft,
  toExpression,
  type ScheduleDraft,
} from './schedule';

const draft = (part: Partial<ScheduleDraft>): ScheduleDraft => ({ ...defaultSchedule, ...part });

test.each([
  [{ choice: 'daily', time: '7:05' }, '5 7 * * *', 'Every day at 07:05'],
  [{ choice: 'weekdays', time: '18:30' }, '30 18 * * 1-5', 'Weekdays at 18:30'],
  [{ choice: 'weekly', days: [3, 1, 0], time: '9' }, '0 9 * * 0,1,3', 'Mon, Wed, Sun at 09:00'],
  [{ choice: 'monthly', dayOfMonth: '15' }, '0 9 15 * *', 'Day 15 of every month at 09:00'],
  [{ choice: 'hourly' }, '0 * * * *', 'Every hour'],
  [{ choice: 'hourly', everyHours: 6, minute: '20' }, '20 */6 * * *', 'Every 6 hours at minute 20'],
  [{ choice: 'minutes', everyMinutes: 1 }, '* * * * *', 'Every minute'],
  [{ choice: 'minutes', everyMinutes: 15 }, '*/15 * * * *', 'Every 15 minutes'],
  [
    { choice: 'custom', expression: '  0 9   1,15 * mon ' },
    '0 9 1,15 * mon',
    'Cron 0 9 1,15 * mon',
  ],
] satisfies readonly [Partial<ScheduleDraft>, string, string][])(
  '%j becomes %s',
  (part, expression, words) => {
    expect(toExpression(draft(part))).toEqual({ expression });
    expect(describeSchedule(expression)).toBe(words);
    expect(toExpression(toDraft(expression))).toEqual({ expression });
    expect(toDraft(expression).choice).toBe(part.choice);
  },
);

test.each([
  [{ choice: 'daily', time: '25:00' }, 'time'],
  [{ choice: 'weekly', days: [] }, 'days'],
  [{ choice: 'weekly', time: '' }, 'time'],
  [{ choice: 'monthly', dayOfMonth: '32' }, 'dayOfMonth'],
  [{ choice: 'monthly', dayOfMonth: '0' }, 'dayOfMonth'],
  [{ choice: 'hourly', minute: '60' }, 'minute'],
  [{ choice: 'hourly', minute: '' }, 'minute'],
  [{ choice: 'custom', expression: '' }, 'schedule'],
  [{ choice: 'custom', expression: '0 9 * *' }, 'schedule'],
] satisfies readonly [Partial<ScheduleDraft>, string][])('%j names the field %s', (part, field) => {
  expect(toExpression(draft(part))).toEqual({
    problem: { field, message: expect.any(String) as string },
  });
});

test.each([
  '0 9 * * mon-fri',
  '0 9 * * 1,1',
  '0 9 * * 7',
  '00 09 * * *',
  '*/7 * * * *',
  '60 9 * * *',
  '0 24 * * *',
  '0 9 32 * *',
  '0 9 1 1 *',
  '0 9 1 * 1',
  '0 */5 * * *',
  '5,10 9 * * *',
])('keeps %s as it was written', (expression) => {
  expect(toDraft(expression)).toMatchObject({ choice: 'custom', expression });
  expect(toExpression(toDraft(expression))).toEqual({ expression });
  expect(describeSchedule(expression)).toBe(`Cron ${expression}`);
});

test('every offered step is read back as the choice it came from', () => {
  for (const everyHours of hourSteps) {
    const result = toExpression(draft({ choice: 'hourly', everyHours }));
    expect('expression' in result && toDraft(result.expression)).toMatchObject({ everyHours });
  }
  for (const everyMinutes of minuteSteps) {
    const result = toExpression(draft({ choice: 'minutes', everyMinutes }));
    expect('expression' in result && toDraft(result.expression)).toMatchObject({ everyMinutes });
  }
});
