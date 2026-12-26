import type { Table } from '../markdown/blocks';

const step = 4;
const fewest = 4;
const most = 36;
const pixelsPerCharacter = 8;
const spare = 1;
const firstWideCharacter = 0x1100;

function lengthOf(cell: string): number {
  const text = cell.slice(0, 4 * most).replace(/\]\([^)]*\)|[*`~[\]]/g, '');
  let length = 0;
  for (const character of text.slice(0, most)) {
    length += (character.codePointAt(0) ?? 0) >= firstWideCharacter ? 2 : 1;
  }
  return length;
}

export function columnWidths({ header, rows }: Pick<Table, 'header' | 'rows'>): readonly number[] {
  const longest = header.map(lengthOf);
  for (const { cells } of rows) {
    cells.forEach((cell, column) => {
      longest[column] = Math.max(longest[column] ?? 0, lengthOf(cell));
    });
  }
  return longest.map(
    (length) =>
      Math.min(most, Math.max(fewest, Math.ceil((length + spare) / step) * step)) *
      pixelsPerCharacter,
  );
}
