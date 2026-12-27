import type { BatteryHistory } from '@tsynapse/api';

import { momentsOf, wasSilent, type Moment } from './battery-levels';

const hour = 3_600_000;
const leastPoints = 10;
const moreThanUsual = 1.5;
const mostShown = 3;

type Run = readonly Moment[];

export type Fall = {
  readonly from: number;
  readonly until: number;
  readonly high: number;
  readonly low: number;
};

const lostIn = ({ high, low }: Fall) => high - low;

function runsOf(moments: Run): readonly Run[] {
  const runs: Moment[][] = [];
  let before: Moment | undefined;
  for (const now of moments) {
    const goesOn = before && !before.charging && !wasSilent(before, now);
    if (goesOn) runs.at(-1)?.push(now);
    else if (!now.charging) runs.push([now]);
    before = now;
  }
  return runs;
}

function lossIn(run: Run, start: number, end: number): number {
  const [first, last] = [run[start], run[end]];
  return first && last ? first.level - last.level : 0;
}

function lossInAnHour(run: Run, start: number, end: number): number {
  const time = (run[end]?.at ?? 0) - (run[start]?.at ?? 0);
  return time > 0 ? (lossIn(run, start, end) * hour) / time : 0;
}

function usualLoss(runs: readonly Run[]): number {
  let lost = 0;
  let time = 0;
  for (const run of runs) {
    lost += lossIn(run, 0, run.length - 1);
    time += (run.at(-1)?.at ?? 0) - (run[0]?.at ?? 0);
  }
  return time > 0 ? (lost * hour) / time : 0;
}

function fallsIn(run: Run, least: number): readonly Fall[] {
  const fast: { start: number; end: number }[] = [];
  let end = 0;
  run.forEach(({ at }, start) => {
    while ((run[end + 1]?.at ?? Infinity) <= at + hour) end += 1;
    if (lossIn(run, start, end) < least) return;
    const last = fast.at(-1);
    if (last && start <= last.end) last.end = end;
    else fast.push({ start, end });
  });
  return fast.flatMap((stretch) => {
    let { start, end: stop } = stretch;
    while (start < stop && lossInAnHour(run, start, start + 1) < least) start += 1;
    while (start < stop && lossInAnHour(run, stop - 1, stop) < least) stop -= 1;
    const [first, last] = [run[start], run[stop]];
    return first && last
      ? [{ from: first.at, until: last.at, high: first.level, low: last.level }]
      : [];
  });
}

export function fastFalls(history: BatteryHistory): readonly Fall[] {
  const runs = runsOf(momentsOf(history));
  const least = Math.max(leastPoints, moreThanUsual * usualLoss(runs));
  return runs
    .flatMap((run) => fallsIn(run, least))
    .filter((fall) => lostIn(fall) >= leastPoints)
    .sort((one, other) => lostIn(other) - lostIn(one))
    .slice(0, mostShown);
}
