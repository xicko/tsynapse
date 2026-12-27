import { dayInWords } from './day-text';
import { asClock, asDay, notAnHour, outsideOf } from './writings';

test.each([
  ['2026-12-26', '2026-12-26'],
  [' 2026-1-5 ', '2026-01-05'],
  ['2026/01/31', '2026-01-31'],
  ['26 Dec 2026', '2026-12-26'],
  ['Sat 26 December 2026', '2026-12-26'],
  ['26. 12. 2026', '2026-12-26'],
  ['29 Feb 2028', '2028-02-29'],
])('the day %j is understood', (text, day) => {
  expect(asDay.parse(text)).toBe(day);
});

test.each(['', '12/11/2026', '2026-02-29', '2026-13-01', '26 Foo 2026', '26 Dec', 'tomorrow'])(
  'the day %j is refused instead of guessed',
  (text) => {
    expect(asDay.parse(text)).toBeUndefined();
  },
);

test('what a field shows can be typed again', () => {
  for (const day of ['2026-12-26', '2027-05-01', '2028-02-29']) {
    expect(asDay.parse(asDay.shown(day))).toBe(day);
    expect(asDay.parse(dayInWords(day))).toBe(day);
  }
  expect(dayInWords('2026-12-26')).toBe('Saturday, 26 December 2026');
});

test.each([
  ['7', '07:00'],
  ['0730', '07:30'],
  ['7h45', '07:45'],
  ['7:30 pm', '19:30'],
  ['12 am', '00:00'],
  ['23.59', '23:59'],
])('the time %j is understood', (text, time) => {
  expect(asClock.parse(text)).toBe(time);
});

test.each(['', '24:00', '7:60', '9:5', '0 am', '-1', '9:30:00', '13 pm', 'noon'])(
  'the time %j is refused',
  (text) => {
    expect(asClock.parse(text)).toBeUndefined();
  },
);

test('only a whole hour is an hour', () => {
  expect([notAnHour('07:00'), notAnHour('07:30')]).toEqual([
    undefined,
    'Only whole hours, such as 07:00',
  ]);
});

test('a day outside of the limits says which day is the last one', () => {
  const problemOf = outsideOf({ earliest: '2026-12-10', latest: '2027-02-20' });
  expect(problemOf('2026-12-10')).toBeUndefined();
  expect(problemOf('2026-12-09')).toBe('Not before Thu 10 Dec 2026');
  expect(problemOf('2027-02-21')).toBe('Not after Sat 20 Feb 2027');
});
