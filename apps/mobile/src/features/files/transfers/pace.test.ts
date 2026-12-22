import { createPace } from './pace';

const smallest = 256 << 10;
const largest = 4 << 20;

test('grows on a fast connection and stops at the largest piece', () => {
  const pace = createPace();
  const sizes = Array.from({ length: 6 }, () => {
    const size = pace.next(Infinity);
    pace.took(size, 10);
    return size;
  });
  expect(sizes).toEqual([512 << 10, 1 << 20, 2 << 20, largest, largest, largest]);
});

test('shrinks on a slow connection, but not below the smallest piece', () => {
  const pace = createPace();
  for (let piece = 0; piece < 5; piece += 1) pace.took(pace.next(Infinity), 60_000);
  expect(pace.next(Infinity)).toBe(smallest);
});

test('shrinks after a failure and never asks for more than is left', () => {
  const pace = createPace();
  pace.slowDown();
  expect(pace.next(Infinity)).toBe(smallest);
  expect(pace.next(10)).toBe(10);
});

test('stays below a small limit of the hub', () => {
  const pace = createPace(1_000);
  pace.took(1_000, 1);
  expect(pace.next(Infinity)).toBe(1_000);
  pace.slowDown();
  expect(pace.next(Infinity)).toBe(1_000);
});
