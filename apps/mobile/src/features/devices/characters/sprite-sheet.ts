export const columns = 4;
export const rows = 4;
export const goofyRows = 9;
export const cellPixels = 64;
export const beat = 160;

export type SpriteProps = {
  readonly source: number;
  readonly rows: number;
  readonly cells: readonly number[];
  readonly size: number;
  readonly phase: number;
  readonly moves: boolean;
  readonly smooth: boolean;
};

export function cellAt(cells: readonly number[], beats: number): number {
  const place = beats % cells.length;
  return cells[place < 0 ? place + cells.length : place] ?? 0;
}

export function beatsUntilChange(cells: readonly number[], beats: number): number {
  const shown = cellAt(cells, beats);
  for (let ahead = 1; ahead < cells.length; ahead += 1) {
    if (cellAt(cells, beats + ahead) !== shown) return ahead;
  }
  return Infinity;
}

export function sharpSize(size: number, pixelRatio: number): number {
  const steps = Math.floor((size * pixelRatio) / cellPixels);
  return steps < 1 ? size : (steps * cellPixels) / pixelRatio;
}
