export type Place = number | 'before' | 'after';

const firstAndLast = 2;
const gapAndLast = 2;

function counted(from: number, to: number): readonly number[] {
  return Array.from({ length: Math.max(0, to - from + 1) }, (_, index) => from + index);
}

export const inside = (page: number, pages: number): number =>
  Math.min(Math.max(1, Math.trunc(page) || 1), Math.max(1, pages));

export function shownPages(page: number, pages: number, places: number): readonly Place[] {
  if (pages <= places) return counted(1, pages);
  const atAnEdge = places - gapAndLast;
  const beside = Math.floor((atAnEdge - firstAndLast - 1) / 2);
  const lastOnes = pages - atAnEdge + 1;
  if (page + beside <= atAnEdge) return [...counted(1, atAnEdge), 'after', pages];
  if (page - beside >= lastOnes) return [1, 'before', ...counted(lastOnes, pages)];
  return [1, 'before', ...counted(page - beside, page + beside), 'after', pages];
}
