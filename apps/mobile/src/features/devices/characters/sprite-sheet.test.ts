import { poses } from './poses';
import { beatsUntilChange, cellAt, sharpSize } from './sprite-sheet';

test('a sheet is read in a circle, also before its start', () => {
  expect([-1, 0, 3, 4].map((beats) => cellAt([5, 6, 7, 8], beats))).toEqual([8, 5, 8, 5]);
});

test('the next turn is only when another cell comes', () => {
  expect(beatsUntilChange([0, 0, 0, 1], 0)).toBe(3);
  expect(beatsUntilChange([0, 0, 0, 1], 3)).toBe(1);
  expect(beatsUntilChange([2, 2], 1)).toBe(Infinity);
});

test('a device that comes online opens its eyes from a still picture', () => {
  expect(poses.online.slice(0, 3)).toEqual([0, 1, 0]);
  expect(poses.online).toHaveLength(30);
});

test.each([
  [64, 1, 1],
  [64, 2, 2],
  [64, 2.625, 2],
  [64, 3, 3],
  [96, 2.625, 3],
])('at %d points and %d pixels for a point, a pixel is %d wide', (size, pixelRatio, steps) => {
  expect((sharpSize(size, pixelRatio) * pixelRatio) / 64).toBeCloseTo(steps);
  expect(sharpSize(size, pixelRatio)).toBeLessThanOrEqual(size);
});

test('a page that is made much smaller keeps the size', () => {
  expect(sharpSize(64, 0.5)).toBe(64);
});
