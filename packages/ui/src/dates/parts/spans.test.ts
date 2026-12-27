import { asDays, asMoment, asMonth, outsideMoments, outsideMonths } from './moments';
import {
  asDateSpan,
  asTimeSpan,
  briefDateSpan,
  howLong,
  howManyDays,
  problemInDates,
} from './spans';

test.each([
  ['26 Dec 2026 – 3 Jan 2027', '2026-12-26/2027-01-03'],
  ['2026-12-26 to 2027-01-03', '2026-12-26/2027-01-03'],
  ['2026-12-26/2027-01-03', '2026-12-26/2027-01-03'],
  ['26 Dec 2026', undefined],
  ['26 Dec 2026 – 3 Jan', undefined],
  ['1 Jan 2027 – 2 Jan 2027 – 3 Jan 2027', undefined],
])('the days %j are read as %j', (text, span) => {
  expect(asDateSpan.parse(text)).toBe(span);
});

test.each([
  ['22:00 – 07:00', '22:00/07:00'],
  ['22-7', '22:00/07:00'],
  ['9 am to 5:30 pm', '09:00/17:30'],
  ['22:00', undefined],
  ['22:00 – 25:00', undefined],
])('the times %j are read as %j', (text, span) => {
  expect(asTimeSpan.parse(text)).toBe(span);
});

test.each([
  ['26 Dec 2026, 07:30', '2026-12-26T07:30'],
  ['Sat 26 Dec 2026 at 7:30 pm', '2026-12-26T19:30'],
  ['2026-12-26T07:30', '2026-12-26T07:30'],
  ['26 Dec 2026', undefined],
  ['07:30', undefined],
])('the moment %j is read as %j', (text, moment) => {
  expect(asMoment.parse(text)).toBe(moment);
});

test.each([
  ['Dec 2026', '2026-12'],
  ['december 2026', '2026-12'],
  ['2026-1', '2026-01'],
  ['2026-13', undefined],
  ['Foo 2026', undefined],
])('the month %j is read as %j', (text, month) => {
  expect(asMonth.parse(text)).toBe(month);
});

test('what a field shows can be typed again', () => {
  expect(asDateSpan.parse(asDateSpan.shown('2026-12-26/2027-01-03'))).toBe('2026-12-26/2027-01-03');
  expect(asTimeSpan.shown('22:00/07:00')).toBe('22:00 – 07:00, next day');
  expect(asTimeSpan.parse(asTimeSpan.shown('22:00/07:00'))).toBe('22:00/07:00');
  expect(asMoment.parse(asMoment.shown('2026-12-26T07:30'))).toBe('2026-12-26T07:30');
  expect(asMonth.parse(asMonth.shown('2026-12'))).toBe('2026-12');
});

test('a span says how long it is, also over midnight, a leap day and the change of the clock', () => {
  expect(howManyDays('2028-02-28/2028-03-01')).toBe('3 days');
  expect(howManyDays('2026-03-28/2026-03-29')).toBe('2 days');
  expect(howManyDays('2026-12-26/2026-12-26')).toBe('1 day');
  expect(howLong('22:00/07:30')).toBe('9 hours 30 minutes, until the next day');
  expect(howLong('07:00/08:00')).toBe('1 hour');
});

test('limits hold for both ends of a span, for a month and for a moment', () => {
  const problemOf = problemInDates({ earliest: '2026-12-10', latest: '2027-02-20' });
  expect(problemOf('2026-12-10/2027-02-20')).toBeUndefined();
  expect(problemOf('2026-12-09/2026-12-12')).toBe('Not before Thu 10 Dec 2026');
  expect(problemOf('2027-02-01/2027-02-21')).toBe('Not after Sat 20 Feb 2027');
  expect(problemOf('2026-12-20/2026-12-19')).toBe('The last day is before the first');
  const monthOf = outsideMonths({ earliest: '2026-12-10', latest: '2027-02' });
  expect(['2026-11', '2026-12', '2027-03'].map(monthOf)).toEqual([
    'Not before December 2026',
    undefined,
    'Not after February 2027',
  ]);
  const momentOf = outsideMoments({ earliest: '2026-12-26T07:30' });
  expect(momentOf('2026-12-26T07:29')).toBe('Not before Sat 26 Dec 2026, 07:30');
  expect(momentOf('2026-12-26T07:30')).toBeUndefined();
});

test('many days are counted instead of listed, and a year is written once', () => {
  expect(asDays.shown('2026-12-26,2026-12-28')).toBe('Sat 26 Dec, Mon 28 Dec 2026');
  expect(asDays.shown('2026-12-26,2026-12-28,2027-01-03')).toBe(
    'Sat 26 Dec, Mon 28 Dec 2026, Sun 3 Jan 2027',
  );
  expect(asDays.shown('2026-12-26,2026-12-28,2026-12-29,2026-12-30')).toBe(
    'Sat 26 Dec, Mon 28 Dec 2026 and 2 more',
  );
});

test.each([
  ['2026-12-20', '2026-12-26', '20 Dec – 26 Dec 2026'],
  ['2026-12-26', '2027-01-03', '26 Dec 2026 – 3 Jan 2027'],
  ['2026-12-26', '2026-12-26', '26 Dec 2026'],
])('the days from %s to %s are written in short', (first, last, text) => {
  expect(briefDateSpan({ first, last })).toBe(text);
});
