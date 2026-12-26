import { momentsOf, withGaps, type Point } from './points';
import { endsOf, type Range, type Size } from './range';

const middle = 0.5;

function shareOf(value: number, first: number, last: number): number {
  return last === first ? middle : (value - first) / (last - first);
}

export function thinPath(
  points: readonly Point[],
  range: Range,
  { width, height, edge }: Size,
): string {
  const { from, until, low, high } = endsOf(momentsOf([{ name: '', points }]), range);
  const pieces: string[][] = [[]];
  for (const { at, value } of withGaps(points, range.longestStep)) {
    if (value === undefined || !Number.isFinite(value)) {
      pieces.push([]);
      continue;
    }
    const x = edge + shareOf(at, from, until) * (width - 2 * edge);
    const share = Math.min(1, Math.max(0, shareOf(value, low, high)));
    const y = height - edge - share * (height - 2 * edge);
    pieces.at(-1)?.push(`${Number(x.toFixed(1))},${Number(y.toFixed(1))}`);
  }
  return pieces
    .filter(({ length }) => length > 0)
    .map((piece) => `M${piece.join('L')}${piece.length === 1 ? 'Z' : ''}`)
    .join('');
}
