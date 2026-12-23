import { toSpliced } from './older-webkit';

const letters = ['a', 'b', 'c', 'd'];

test.each([
  ['removes', [1, 2], ['a', 'd']],
  ['adds', [1, 0, 'x', 'y'], ['a', 'x', 'y', 'b', 'c', 'd']],
  ['counts from the end', [-1, 1], ['a', 'b', 'c']],
  ['drops the rest without a count', [2], ['a', 'b']],
] as const)('%s in a copy', (_, change, expected) => {
  const [start, ...rest] = change;
  const list = [...letters];
  expect(toSpliced.apply(list, [start, ...rest])).toEqual(expected);
  expect(list).toEqual(letters);
});

test('it does not show up when a list is looped over by key', () => {
  expect(Object.keys(Array.prototype)).toEqual([]);
});
