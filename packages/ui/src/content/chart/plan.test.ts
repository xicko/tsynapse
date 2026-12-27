import { planOf } from './plan';
import { thinPath } from './thin-path';
import { momentsOf, nearest } from './points';
import { whenOf } from './words-of-time';

const size = { width: 100, height: 20, edge: 0 };
const range = { from: 0, until: 10, low: 0, high: 100 };
const pairs = (...all: readonly (readonly [number, number | undefined])[]) =>
  all.map(([at, value]) => ({ at, value }));

test('a line breaks where nothing was measured, and a single measure is a dot', () => {
  const points = pairs([1, 0], [2, 50], [3, undefined], [4, 100], [5, 250], [9, 0]);
  expect(thinPath(points, { ...range, longestStep: 1.5 }, size)).toBe(
    'M10,20L20,16M40,12L50,0M90,20Z',
  );
  expect(thinPath(pairs([1, undefined], [2, Number.NaN]), range, size)).toBe('');
});

test('what is below the lowest value stays inside of the drawing', () => {
  expect(thinPath(pairs([0, 5], [10, 60]), { ...range, low: 20 }, size)).toBe('M0,20L100,10');
});

test('lines that were measured at different times keep their own values at each one', () => {
  const lines = [
    { name: 'Sent', points: pairs([2, 7], [1, 5]) },
    { name: 'Received', points: pairs([2, undefined], [3, 9]) },
  ];
  expect(momentsOf(lines)).toEqual([
    { at: 1, values: [5, undefined] },
    { at: 2, values: [7, undefined] },
    { at: 3, values: [undefined, 9] },
  ]);
});

test.each([
  ['nothing at all', []],
  ['one measure', pairs([5, 3])],
  ['only zeros', pairs([1, 0], [2, 0])],
])('%s has a plan with numbers only', (_, points) => {
  const { places, levels, paths } = planOf([{ name: 'One', points }], {}, size);
  const numbers = [...places, ...levels.map(({ y }) => y)];
  expect(numbers.every(Number.isFinite)).toBe(true);
  expect(paths.join('')).not.toMatch(/NaN|Infinity/);
});

test('the days on the axis have the same distance, also over the end of a month', () => {
  const at = (month: number, day: number) => new Date(2026, month, day).getTime();
  const points = [at(11, 27), at(12, 2)].map((moment) => ({ at: moment, value: 1 }));
  const { times } = planOf([{ name: 'One', points }], {}, { width: 280, height: 20, edge: 0 });
  expect(times.map(({ text }) => text)).toEqual(['28 Dec', '30 Dec', '1 Jan']);
});

test('a finger reads the measure that is nearest', () => {
  const places = [0, 10, 30, 31];
  expect([-9, 4, 5, 6, 20, 30.6, 99].map((x) => nearest(places, x))).toEqual([0, 0, 0, 1, 1, 3, 3]);
});

test('a moment says as much of its time as the others need', () => {
  const at = (day: number, hour = 0) => new Date(2026, 11, day, hour, 5 * hour).getTime();
  expect(whenOf(at(3), [at(1), at(9)])).toBe('3 Dec');
  expect(whenOf(at(3, 1), [at(3, 1), at(3, 5)])).toBe('01:05');
  expect(whenOf(at(3, 1), [at(1, 1), at(9, 1)])).toBe('3 Dec, 01:05');
});
