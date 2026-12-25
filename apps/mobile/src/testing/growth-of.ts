type Usage = { readonly user: number; readonly system: number };
type Computer = { readonly cpuUsage: (since?: Usage) => Usage };

const { cpuUsage } = jest.requireActual<Computer>('node:process');

const rounds = 3;
const leastMeasured = 1_000;

function processorTime(work: () => void): number {
  const before = cpuUsage();
  work();
  const { user, system } = cpuUsage(before);
  return user + system;
}

export const timesLonger = 8;
export const surelyNotLinear = 3 * timesLonger;

export function growthOf(size: number, work: (size: number) => void): number {
  const leastTime = (length: number) =>
    Math.min(...Array.from({ length: rounds }, () => processorTime(() => work(length))));
  const short = leastTime(size / timesLonger);
  return leastTime(size) / Math.max(short, leastMeasured);
}
