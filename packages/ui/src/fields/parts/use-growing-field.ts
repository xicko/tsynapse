import { useHeightOfLines } from '../../components/height-of-lines';

export function useGrowingField(_text: string, mostLines?: number, room = Infinity): object {
  const tallest = Math.min(useHeightOfLines(mostLines), room);
  return { numberOfLines: undefined, ...(Number.isFinite(tallest) ? { maxH: tallest } : {}) };
}
