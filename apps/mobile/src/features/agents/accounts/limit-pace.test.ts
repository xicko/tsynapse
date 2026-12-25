import { emptyAt, paceShown } from './limit-pace';

const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;
const now = new Date(2026, 0, 7, 12, 0).getTime();
const at = (length: number) => new Date(now + length).toISOString();

const weekly = (used: number, resetsIn: number) => ({
  name: '7 days',
  used,
  resetsAt: at(resetsIn),
  windowMinutes: 10_080,
});

const said = (limit: Parameters<typeof paceShown>[0], measuredAt = at(0)) =>
  paceShown(limit, { measuredAt, now });

test('a limit that ends before its reset says when and how much too early', () => {
  expect(emptyAt(weekly(60, 4 * day), at(0))).toBe(at(2 * day));
  expect(said(weekly(60, 4 * day))).toBe(
    'At this speed it is used up about Fri 12:00, 2 days before that',
  );
  const session = { name: '5 hours', used: 80, resetsAt: at(2 * hour), windowMinutes: 300 };
  expect(said(session)).toBe('At this speed it is used up about 12:45, 1 h before that');
});

test.each([
  ['lasts', weekly(40, 4 * day)],
  ['ends just before the reset', weekly(44, 4 * day)],
  ['has only begun', weekly(30, 6.5 * day)],
  ['is hardly used', weekly(4, 6 * day)],
  ['is used up', weekly(100, 4 * day)],
  ['has no reset', { name: '7 days', used: 60, windowMinutes: 10_080 }],
  ['has no length', { name: '7 days', used: 60, resetsAt: at(4 * day) }],
  ['has started again', weekly(60, -hour)],
  ['ends later than its length allows', weekly(60, 8 * day)],
])('a limit that %s gets no guess', (_, limit) => {
  expect(said(limit)).toBeUndefined();
});

test('old values and a guess that is over get no words', () => {
  expect(said(weekly(60, 4 * day), at(-16 * minute))).toBeUndefined();
  const session = { name: '5 hours', used: 99, resetsAt: at(2 * hour), windowMinutes: 300 };
  expect(said(session, at(-10 * minute))).toBeUndefined();
});
