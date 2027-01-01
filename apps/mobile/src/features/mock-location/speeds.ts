export type Going = 'foot' | 'bike' | 'car';

export const usualKmh: Readonly<Record<Going, number>> = { foot: 5, bike: 18, car: 50 };

export const leastKmh = 1;
export const mostKmh = 1000;

const steps = [
  ...[1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 14, 16, 18, 20, 25, 30, 35, 40, 45, 50, 60, 70, 80, 90],
  ...[100, 110, 120, 130, 140, 160, 180, 200],
] as const;

export const lastStep = steps.length - 1;

export const kmhAt = (step: number): number => steps[step] ?? leastKmh;

export function stepOf(kmh: number): number {
  const above = steps.findIndex((speed) => speed >= kmh);
  if (above === -1) return lastStep;
  const under = steps[above - 1];
  if (under === undefined) return above;
  return kmhAt(above) - kmh < kmh - under ? above : above - 1;
}

const metersInKm = 1000;
const secondsInHour = 3600;
const decimals = 1000;

export const toMetersPerSecond = (kmh: number): number =>
  Math.round((kmh * metersInKm * decimals) / secondsInHour) / decimals;

export const toKmh = (metersPerSecond: number): number =>
  Math.round((metersPerSecond * secondsInHour) / metersInKm);
