export type Point = { readonly at: number; readonly value: number | undefined };
export type Line = { readonly name: string; readonly points: readonly Point[] };
export type Moment = { readonly at: number; readonly values: readonly (number | undefined)[] };

const colors = ['series1', 'series2', 'series3', 'series4', 'series5'] as const;

export const colorOf = (index: number) => colors[index] ?? 'textMuted';

export function withGaps(points: readonly Point[], longest: number | undefined): readonly Point[] {
  if (longest === undefined) return points;
  return points.flatMap((point, index) => {
    const before = points[index - 1];
    return before && point.at - before.at > longest
      ? [{ at: before.at, value: undefined }, point]
      : [point];
  });
}

export function momentsOf(lines: readonly Line[]): readonly Moment[] {
  const moments = new Map<number, (number | undefined)[]>();
  lines.forEach(({ points }, index) => {
    for (const { at, value } of points) {
      if (value === undefined || !Number.isFinite(value)) continue;
      const values = moments.get(at) ?? lines.map(() => undefined);
      values[index] = value;
      moments.set(at, values);
    }
  });
  return Array.from(moments, ([at, values]) => ({ at, values })).sort(
    (one, other) => one.at - other.at,
  );
}

export function nearest(places: readonly number[], wanted: number): number {
  'worklet';
  let low = 0;
  let high = places.length - 1;
  while (low < high) {
    const middle = Math.floor((low + high) / 2);
    const here = Math.abs((places[middle] ?? 0) - wanted);
    if (here <= Math.abs((places[middle + 1] ?? 0) - wanted)) high = middle;
    else low = middle + 1;
  }
  return low;
}
