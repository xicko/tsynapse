import { createSpeedometer } from './speedometer';

test('measures the last seconds and starts anew after a step back', () => {
  let now = 0;
  const speedometer = createSpeedometer(() => now);
  const reachedAt = (at: number, bytes: number) => {
    now = at;
    return speedometer.reached(bytes);
  };
  expect(reachedAt(0, 0)).toBeUndefined();
  expect(reachedAt(500, 1_000)).toBeUndefined();
  expect(reachedAt(2_000, 4_000)).toBe(2_000);
  expect(reachedAt(8_000, 10_000)).toBe(1_000);
  expect(reachedAt(14_000, 16_000)).toBe(1_000);
  expect(reachedAt(15_000, 5_000)).toBeUndefined();
  expect(reachedAt(14_000, 6_000)).toBeUndefined();
});
