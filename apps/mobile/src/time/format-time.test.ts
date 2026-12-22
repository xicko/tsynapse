import { exactTime, relativeTime, timeAgo, timeInZone } from './format-time';

const now = Date.parse('2026-03-10T12:00:00Z');
const local = (...parts: [number, number, number, number, number, number]) =>
  new Date(...parts).toISOString();

test.each([
  ['2026-03-10T11:59:30Z', 'just now'],
  ['2026-03-10T11:59:00Z', '1 minute ago'],
  ['2026-03-10T10:30:00Z', '1 hour ago'],
  ['2026-03-08T12:00:00Z', '2 days ago'],
  ['2026-02-07T12:00:00Z', '1 month ago'],
  ['2024-03-09T12:00:00Z', '2 years ago'],
  ['2026-03-10T12:00:30Z', 'in a moment'],
  ['2026-03-10T12:05:00Z', 'in 5 minutes'],
  ['2026-03-12T12:00:00Z', 'in 2 days'],
])('%s is %s', (at, expected) => {
  expect(relativeTime(at, now)).toBe(expected);
});

test('something that happened is never in the future, also when a clock is ahead', () => {
  expect(timeAgo('2026-03-10T12:07:00Z', now)).toBe('just now');
  expect(timeAgo('2026-03-10T11:53:00Z', now)).toBe('7 minutes ago');
});

test('shows the year only when it is not this one', () => {
  expect(exactTime(local(2026, 0, 5, 7, 8, 9), now)).toBe('01/05 - 07:08:09');
  expect(exactTime(local(2025, 11, 31, 23, 0, 0), now)).toBe('2025/12/31 - 23:00:00');
});

test('tells a time in the zone of the job and names that zone', () => {
  const shown = timeInZone('2026-03-10T23:30:00Z', 'Asia/Tokyo', now);
  expect(shown).toMatch(/11.*08:30.*\(Asia\/Tokyo\)$/);
  expect(timeInZone('2026-03-10T00:15:00Z', 'UTC', now)).toMatch(/00:15/);
});

test('falls back to UTC for a zone that this device does not know', () => {
  expect(timeInZone('2026-03-10T23:30:00Z', 'Moon/Base', now)).toMatch(/23:30.*\(UTC\)$/);
});
