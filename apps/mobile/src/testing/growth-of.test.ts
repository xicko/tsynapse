import { growthOf, surelyNotLinear, timesLonger } from './growth-of';

type Crypto = {
  readonly pbkdf2: (
    password: string,
    salt: string,
    rounds: number,
    length: number,
    digest: string,
    done: () => void,
  ) => void;
};

const { pbkdf2 } = jest.requireActual<Crypto>('node:crypto');

function workOfAnotherThread(): Promise<void> {
  return new Promise((done) => {
    pbkdf2('a', 'b', 100_000, 64, 'sha512', done);
  });
}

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

it.each([1, 2, 3, 4])('does not count what other threads do meanwhile, time %i', async () => {
  const beside: Promise<void>[] = [];
  const growth = growthOf(timesLonger, (size) => {
    if (size === timesLonger) beside.push(...Array.from({ length: 4 }, workOfAnotherThread));
    steps(size * 500_000);
  });
  await Promise.all(beside);
  expect(growth).toBeLessThan(surelyNotLinear);
});
