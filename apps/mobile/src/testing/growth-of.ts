type Usage = { readonly user: number; readonly system: number };
type Computer = { readonly threadCpuUsage: (since?: Usage) => Usage };

const { threadCpuUsage } = jest.requireActual<Computer>('node:process');

const rounds = 3;
const leastMeasured = 1_000;

function timeOfThisThread(work: () => void): number {
  const before = threadCpuUsage();
  work();
  const { user, system } = threadCpuUsage(before);
  return user + system;
}

export const timesLonger = 8;
export const surelyNotLinear = 3 * timesLonger;

export function growthOf(size: number, work: (size: number) => void): number {
  const leastTime = (length: number) =>
    Math.min(...Array.from({ length: rounds }, () => timeOfThisThread(() => work(length))));
  const short = leastTime(size / timesLonger);
  return leastTime(size) / Math.max(short, leastMeasured);
}
