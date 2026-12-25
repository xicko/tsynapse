import { momentWords, quickTimes, resetOf, whenWords } from './moments';

const at = (text: string) => new Date(text).getTime();
const labels = (now: string, reset?: Date) => quickTimes(at(now), reset).map(({ label }) => label);

test('offers the times that make sense at this hour', () => {
  expect(labels('2026-01-05T15:00:00')).toEqual(['Tonight 23:30', 'Tomorrow 07:00']);
  expect(labels('2026-01-05T23:45:00')).toEqual(['Tomorrow 07:00']);
  expect(labels('2026-01-05T02:00:00')).toEqual(['Tonight 23:30', 'Today 07:00']);
  expect(labels('2026-01-05T15:00:00', new Date('2026-01-05T18:21:00'))).toContain(
    'When the limit resets, Tonight 18:21',
  );
});

test('names a day in plain words', () => {
  const now = at('2026-01-05T15:00:00');
  expect(momentWords('2026-01-05T16:00:00', now)).toBe('Today 16:00');
  expect(momentWords('2026-01-08T07:30:00', now)).toBe('Thu 07:30');
  expect(momentWords('2026-02-05T07:30:00', now)).toBe('Thu 2026-02-05 07:30');
  expect(whenWords({ schedule: '30 23 * * *' }, now)).toBe('Every day at 23:30');
  expect(whenWords({ schedule: '', runAt: '2026-01-06T07:00:00' }, now)).toBe('Tomorrow 07:00');
});

test('knows when a usage limit resets', () => {
  const now = at('2026-01-05T15:00:00Z');
  const limit = (used: number, resetsAt?: string) => ({
    name: 'limit',
    used,
    ...(resetsAt ? { resetsAt } : {}),
  });
  const early = limit(40, '2026-01-05T17:00:00Z');
  const late = limit(100, '2026-01-09T09:00:00Z');
  const over = limit(100, '2026-01-05T14:00:00Z');
  expect(resetOf({ limits: [early] }, now)?.toISOString()).toBe('2026-01-05T17:01:00.000Z');
  expect(resetOf({ limits: [early, late] }, now)?.toISOString()).toBe('2026-01-09T09:01:00.000Z');
  expect(resetOf({ limits: [over, limit(3)] }, now)).toBeUndefined();
  expect(resetOf(undefined, now)).toBeUndefined();
  const waits = { continues: 'limit', continuesAt: '2026-01-05T19:00:00Z' } as const;
  expect(resetOf({ limits: [early] }, now, waits)?.toISOString()).toBe('2026-01-05T19:01:00.000Z');
});
