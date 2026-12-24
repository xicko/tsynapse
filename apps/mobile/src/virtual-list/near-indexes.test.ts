import { nearIndexes } from './near-indexes';

const places = (heights: readonly number[]) => {
  let end = 0;
  return heights.map((height) => {
    const start = end;
    end += height;
    return { start, end };
  });
};
const hundred = places(Array.from({ length: 100 }, () => 100));

test('takes what is at most 1500 px away from what is seen', () => {
  const near = nearIndexes({ startIndex: 50, endIndex: 58, count: 100 }, hundred);
  expect([near[0], near.at(-1)]).toEqual([35, 73]);
});

test('stops at both ends', () => {
  const near = nearIndexes({ startIndex: 0, endIndex: 4, count: 5 }, hundred.slice(0, 5));
  expect(near).toEqual([0, 1, 2, 3, 4]);
});

test('takes few tall rows and many low ones', () => {
  const mixed = places([4_000, 4_000, 900, ...Array.from({ length: 80 }, () => 20)]);
  const near = nearIndexes({ startIndex: 2, endIndex: 2, count: mixed.length }, mixed);
  expect([near[0], near.at(-1)]).toEqual([1, 77]);
});

test('takes only what is seen while no heights are known', () => {
  expect(nearIndexes({ startIndex: 3, endIndex: 5, count: 9 }, [])).toEqual([3, 4, 5]);
});

test('keeps the heading of what is seen, however far up it is', () => {
  const shown = { startIndex: 50, endIndex: 58, count: 100 };
  expect(nearIndexes(shown, hundred, [0, 10, 90]).slice(0, 2)).toEqual([10, 35]);
  expect(nearIndexes(shown, hundred, [40]).slice(0, 2)).toEqual([35, 36]);
});
