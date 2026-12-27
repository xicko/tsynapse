import { characters } from './characters';
import { beatsOfARound, beatsOfMovement, poses, stateWhile, type CharacterState } from './poses';
import { beatsUntilChange, cellAt, columns, rows, sharpSize } from './sprite-sheet';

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

test.each<CharacterState>(['online', 'inUse', 'working', 'glad', 'waking'])(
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

test('no pose asks for a cell that no picture has', () => {
  const asked = Object.values(poses).flatMap(({ cells }) => cells);
  expect(Math.max(...asked)).toBeLessThan(columns * rows);
});

const nothing = { online: true, isWaking: false, isGlad: false, isAtWork: false, isInUse: false };

test.each([
  ['online', nothing],
  ['inUse', { ...nothing, isInUse: true }],
  ['working', { ...nothing, isAtWork: true, isInUse: true }],
  ['glad', { ...nothing, isAtWork: true, isGlad: true }],
  ['offline', { ...nothing, online: false, isGlad: true, isAtWork: true }],
  ['waking', { ...nothing, online: false, isWaking: true }],
  ['online', { ...nothing, isWaking: true }],
])('it is %s while %j', (state, doing) => {
  expect(stateWhile(doing)).toBe(state);
});
