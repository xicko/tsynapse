import type * as Clock from '@/time/format-time';
import type * as Days from '../../../../packages/ui/src/dates/parts/day-text';

const now = new Date(2026, 11, 27, 15, 0).getTime();
const at = (month: number, date: number, year = 2026) =>
  new Date(year, month - 1, date, 14, 5).toISOString();

let clock: typeof Clock;
let days: typeof Days;

beforeAll(() =>
  jest.isolateModulesAsync(async () => {
    const [{ speak }, { messages }] = await Promise.all([import('./speak'), import('./mn.po')]);
    speak('mn', messages);
    clock = await import('@/time/format-time');
    days = await import('../../../../packages/ui/src/dates/parts/day-text');
  }),
);

test('a time is told in Mongolian', () => {
  expect([
    clock.timeAgo(at(12, 27), now),
    clock.timeAgo(at(12, 24), now),
    clock.timeUntil(new Date(now + 5 * 60_000).toISOString(), now),
    clock.clockTime(at(12, 23), now),
    clock.dayName(at(12, 26), now),
    clock.fullTime(at(3, 1, 2025), now),
  ]).toEqual([
    '55 минутын өмнө',
    '3 өдрийн өмнө',
    '5 минутын дараа',
    'Лх 14:05',
    'Өчигдөр',
    '2025 оны 3-р сарын 1, Бя, 14:05',
  ]);
});

test('a date that a field shows can be typed again', () => {
  const day = '2026-12-07';
  const shown = [days.shortDay(day), days.dayInWords(day)];
  expect(shown).toEqual(['2026 оны 12-р сарын 7, Да', '2026 оны 12-р сарын 7, Даваа']);
  expect(shown.map(days.parseDay)).toEqual([day, day]);
  expect(days.parseMonth(days.monthInWords(2026, 12))).toBe('2026-12');
});

test('the head of a calendar names the days in two letters', () => {
  expect(days.weekdays).toEqual(['Да', 'Мя', 'Лх', 'Пү', 'Ба', 'Бя', 'Ня']);
});
