import {
  clockTime,
  comingTime,
  dayName,
  exactTime,
  fullTime,
  shortTime,
  timeAgo,
  timeHereAndIn,
  timeInDay,
  timeLeft,
  timeUntil,
  untilTime,
} from './format-time';

type Parts = [year: number, month: number, day: number, hour: number, minute: number];

const local = (...[year, month, day, hour, minute]: Parts) =>
  new Date(year, month - 1, day, hour, minute, 9).toISOString();
const now = Date.parse(local(2026, 3, 11, 14, 30));

test.each([
  ['right now', local(2026, 3, 11, 14, 30), 'now', '14:30'],
  ['with a clock that is ahead', local(2026, 3, 11, 14, 37), 'now', '14:37'],
  ['minutes ago', local(2026, 3, 11, 14, 25), '5 min', '14:25'],
  ['earlier today', local(2026, 3, 11, 0, 5), '00:05', '00:05'],
  ['last night', local(2026, 3, 10, 23, 55), 'Tue 23:55', 'Tue 23:55'],
  ['six days ago', local(2026, 3, 5, 9, 0), 'Thu 09:00', 'Thu 09:00'],
  ['on the same weekday a week ago', local(2026, 3, 4, 9, 0), '4 Mar', '4 Mar 09:00'],
  ['in another year', local(2025, 12, 11, 9, 0), '11 Dec 2025', '11 Dec 2025 09:00'],
])('something %s has one short form and one with its clock', (_, at, short, clock) => {
  expect(shortTime(at, now)).toBe(short);
  expect(clockTime(at, now)).toBe(clock);
});

test('a few minutes past midnight, the evening before still counts in minutes', () => {
  expect(shortTime(local(2026, 3, 10, 23, 50), Date.parse(local(2026, 3, 11, 0, 5)))).toBe(
    '15 min',
  );
});

test.each([
  [local(2026, 3, 11, 14, 37), 'just now'],
  [local(2026, 3, 11, 14, 29), '1 min ago'],
  [local(2026, 3, 11, 12, 0), '2 h ago'],
  [local(2026, 3, 9, 14, 30), '2 days ago'],
  [local(2026, 2, 7, 14, 30), '1 month ago'],
  [local(2024, 3, 9, 14, 30), '2 years ago'],
])('%s was %s', (at, expected) => {
  expect(timeAgo(at, now)).toBe(expected);
});

test.each([
  [-1_000, 'now'],
  [30_000, 'in less than a minute'],
  [5 * 60_000 - 1, 'in 5 min'],
  [3 * 3_600_000, 'in 3 h'],
  [7 * 24 * 3_600_000 - 60_000, 'in 7 days'],
])('%i ms ahead is %s', (ahead, expected) => {
  expect(timeUntil(new Date(now + ahead).toISOString(), now)).toBe(expected);
});

test.each([
  [8 * 3_600_000, '8 h'],
  [8 * 3_600_000 - 1_000, '7 h 59 min'],
  [3_600_000, '1 h'],
  [3_599_000, '59:59'],
  [10 * 60_000, '10:00'],
  [9_200, '0:10'],
  [0, undefined],
  [-3_600_000, undefined],
])('%i ms before the end there is %s left', (ahead, expected) => {
  expect(timeLeft(new Date(now + ahead).toISOString(), now)).toBe(expected);
});

test('details give the weekday and the date, and the year only when it is not this one', () => {
  expect(fullTime(local(2026, 1, 5, 7, 8), now)).toBe('Mon 5 Jan, 07:08');
  expect(fullTime(local(2025, 12, 31, 23, 0), now)).toBe('Wed 31 Dec 2025, 23:00');
  expect(exactTime(local(2026, 1, 5, 7, 8), now)).toBe('Mon 5 Jan, 07:08:09');
});

test.each([
  [local(2026, 3, 11, 14, 37), 'Today'],
  [local(2026, 3, 11, 0, 0), 'Today'],
  [local(2026, 3, 10, 23, 59), 'Yesterday'],
  [local(2026, 3, 9, 23, 59), 'Mon 9 Mar'],
  [local(2025, 12, 31, 12, 0), 'Wed 31 Dec 2025'],
])('%s belongs to the day %s', (at, day) => {
  expect(dayName(at, now)).toBe(day);
});

test('a time to come names its day only when it is not within a day', () => {
  expect(comingTime(new Date(now + 60_000).toISOString(), now)).toMatch(/^\d\d:\d\d$/);
  expect(comingTime(new Date(now + 20 * 3_600_000).toISOString(), now)).toMatch(/^\d\d:\d\d$/);
  expect(comingTime(local(2026, 3, 15, 4, 0), now)).toBe('Sun 04:00');
  expect(comingTime(local(2026, 3, 19, 4, 0), now)).toBe('19 Mar 04:00');
});

test('an end that stands alone says that it is tomorrow', () => {
  expect(untilTime(new Date(now + 60_000).toISOString(), now)).toMatch(/^\d\d:\d\d$/);
  expect(untilTime(local(2026, 3, 12, 4, 0), now)).toBe('tomorrow 04:00');
  expect(untilTime(local(2026, 3, 15, 4, 0), now)).toBe('Sun 04:00');
});

test('a time under the heading of its day does not name the day', () => {
  expect(timeInDay(local(2026, 3, 11, 9, 5), now)).toBe('09:05');
  expect(timeInDay(local(2026, 3, 10, 9, 5), now)).toBe('09:05');
  expect(timeInDay(local(2025, 3, 10, 9, 5), now)).toBe('09:05');
  expect(timeInDay(new Date(now - 5 * 60_000).toISOString(), now)).toBe('5 min');
});

test('a time in another zone is told for here first', () => {
  const at = '2026-03-10T23:30:00Z';
  const here = fullTime(at, now);
  const zones = ['Asia/Tokyo', 'America/New_York'].map((zone) => timeHereAndIn(at, zone, now));
  expect(zones).toContainEqual(expect.stringMatching(/ \((08:30 in Asia\/Tokyo|19:30 in .*)\)$/));
  expect(zones.every((shown) => shown.startsWith(here))).toBe(true);
  expect(timeHereAndIn(at, 'Moon/Base', now)).toBe(here);
  expect(timeHereAndIn(at, Intl.DateTimeFormat().resolvedOptions().timeZone, now)).toBe(here);
});
