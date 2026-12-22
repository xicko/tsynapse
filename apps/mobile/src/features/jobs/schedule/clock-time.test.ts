import { formatClock, parseClock } from './clock-time';

test.each([
  ['09:30', '09:30'],
  ['9:05', '09:05'],
  ['9', '09:00'],
  ['930', '09:30'],
  ['1930', '19:30'],
  ['7.45', '07:45'],
  ['7h45', '07:45'],
  [' 0:00 ', '00:00'],
  ['9 pm', '21:00'],
  ['12am', '00:00'],
  ['12:15 PM', '12:15'],
])('reads %s as %s', (typed, expected) => {
  const clock = parseClock(typed);
  expect(clock && formatClock(clock)).toBe(expected);
});

test.each(['', 'noon', '24:00', '9:60', '9:5', '13 pm', '0 am', '-1', '12345', '9:30:00'])(
  'refuses %j',
  (typed) => expect(parseClock(typed)).toBeUndefined(),
);
