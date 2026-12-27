import { pbkdf2 } from 'node:crypto';
import { promisify } from 'node:util';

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

it('does not count what other threads do meanwhile', async () => {
  const derive = promisify(pbkdf2);
  const beside: Promise<Buffer>[] = [];
  const growth = growthOf(timesLonger, (size) => {
    if (size === timesLonger)
      beside.push(...Array.from({ length: 4 }, () => derive('a', 'b', 100_000, 64, 'sha512')));
    steps(size * 500_000);
  });
  await Promise.all(beside);
  expect(growth).toBeLessThan(surelyNotLinear);
});
