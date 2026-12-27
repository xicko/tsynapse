type Usage = { readonly user: number; readonly system: number };
type Computer = {
  readonly cpuUsage: (since?: Usage) => Usage;
  readonly hrtime: { readonly bigint: () => bigint };
};

const { cpuUsage, hrtime } = jest.requireActual<Computer>('node:process');

const rounds = 3;
const leastMeasured = 1_000;

function timeOfThisThread(work: () => void): number {
  const before = cpuUsage();
  const began = hrtime.bigint();
  work();
  const passed = Number(hrtime.bigint() - began) / 1_000;
  const { user, system } = cpuUsage(before);
  return Math.min(passed, user + system);
}

export const timesLonger = 8;
export const surelyNotLinear = 3 * timesLonger;

export function growthOf(size: number, work: (size: number) => void): number {
  const leastTime = (length: number) =>
    Math.min(...Array.from({ length: rounds }, () => timeOfThisThread(() => work(length))));
  const short = leastTime(size / timesLonger);
  return leastTime(size) / Math.max(short, leastMeasured);
}
