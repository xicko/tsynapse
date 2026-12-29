type Usage = { readonly user: number; readonly system: number };
type Computer = { readonly threadCpuUsage: (since?: Usage) => Usage };

const { threadCpuUsage } = jest.requireActual<Computer>('node:process');

const rounds = 3;
const mostRounds = 9;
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
  let [short, long] = [Infinity, Infinity];
  let growth = Infinity;
  for (let round = 1; round <= mostRounds; round += 1) {
    short = Math.min(
      short,
      timeOfThisThread(() => work(size / timesLonger)),
    );
    long = Math.min(
      long,
      timeOfThisThread(() => work(size)),
    );
    growth = long / Math.max(short, leastMeasured);
    if (round >= rounds && growth < surelyNotLinear) break;
  }
  return growth;
}
