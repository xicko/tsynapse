import { howManyFit } from './how-many-fit';

const widths = { stays: 80, each: [70, 90, 120], more: 44 };

test.each([
  ['nothing is measured yet', 0, 3],
  ['all fit without "More"', 360, 3],
  ['the last one gives its place to "More"', 359, 2],
  ['"More" still fits beside two', 284, 2],
  ['one fits', 283, 1],
  ['none fits', 193, 0],
])('when %s, %i wide, %i are shown', (_, room, shown) => {
  expect(howManyFit(widths, room)).toBe(shown);
});

test('a menu that is always there needs its place, too', () => {
  expect(howManyFit(widths, 404, true)).toBe(3);
  expect(howManyFit(widths, 403, true)).toBe(2);
});

test('"More" is never there for nothing', () => {
  expect(howManyFit({ stays: 80, each: [100], more: 10 }, 179)).toBe(0);
  expect(howManyFit({ stays: 80, each: [100, 5], more: 0 }, 184)).toBe(1);
  expect(howManyFit({ stays: 80, each: [], more: 44 }, 60)).toBe(0);
});
