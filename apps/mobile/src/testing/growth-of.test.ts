import { growthOf, surelyNotLinear, timesLonger } from './growth-of';

function steps(count: number): number {
  let sum = 0;
  for (let index = 0; index < count; index += 1) sum = (sum + index) % 1_000;
  return sum;
}

it('tells work that grows with its square from work that grows with its size', () => {
  expect(growthOf(16_384, (size) => steps(size * 1_000))).toBeLessThan(surelyNotLinear);
  expect(growthOf(16_384, (size) => steps(size * size))).toBeGreaterThan(surelyNotLinear);
});

it('does not take a moment for growth', () => {
  expect(growthOf(timesLonger, steps)).toBeLessThan(surelyNotLinear);
});
