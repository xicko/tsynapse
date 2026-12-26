import { characters } from './characters';
import { beatsOfARound, beatsOfMovement, poses, type CharacterState } from './poses';
import { beatsUntilChange, cellAt, sharpSize } from './sprite-sheet';

test('a sheet is read in a circle, also before its beginning', () => {
  expect([-1, 0, 3, 4].map((beats) => cellAt([5, 6, 7, 8], beats))).toEqual([8, 5, 8, 5]);
});

test('the next turn is only when another cell comes', () => {
  expect(beatsUntilChange([0, 0, 0, 1], 0)).toBe(3);
  expect(beatsUntilChange([0, 0, 0, 1], 3)).toBe(1);
  expect(beatsUntilChange([2, 2], 1)).toBe(Infinity);
});

test('one that sleeps is a single picture', () => {
  expect(poses.offline.cells).toHaveLength(1);
});

test.each<CharacterState>(['online', 'working'])(
  'all that are %s move in the same part of a round, and rest in the other',
  (state) => {
    const { cells, phaseOf } = poses[state];
    const phases = characters.map((_, place) => phaseOf(place));
    const beats = cells.map((_, beats) => beats);
    const moving = beats.filter((now) =>
      phases.some((phase) => cellAt(cells, now + phase) !== cellAt(cells, now - 1 + phase)),
    );
    const places = moving.map((now) => now % beatsOfARound);
    expect(cells.length % beatsOfARound).toBe(0);
    expect(Math.min(...places)).toBeGreaterThanOrEqual(1);
    expect(Math.max(...places)).toBeLessThanOrEqual(beatsOfMovement);
  },
);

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
