import type { Range, VirtualItem } from '@tanstack/react-virtual';

const nearby = 1_500;

type Shown = Pick<Range, 'startIndex' | 'endIndex' | 'count'>;
type Place = Pick<VirtualItem, 'start' | 'end'>;

export function nearIndexes(
  { startIndex, endIndex, count }: Shown,
  places: readonly (Place | undefined)[],
  headings: readonly number[] = [],
): number[] {
  const from = (places[startIndex]?.start ?? 0) - nearby;
  const until = (places[endIndex]?.end ?? 0) + nearby;
  let first = startIndex;
  while (first > 0 && (places[first - 1]?.end ?? -Infinity) > from) first -= 1;
  let last = endIndex;
  while (last < count - 1 && (places[last + 1]?.start ?? Infinity) < until) last += 1;
  const near = Array.from({ length: last - first + 1 }, (_, place) => first + place);
  const heading = headings.findLast((index) => index <= startIndex);
  return heading !== undefined && heading < first ? [heading, ...near] : near;
}
