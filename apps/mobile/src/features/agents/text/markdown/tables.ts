import type { Alignment } from './blocks';

const mostColumns = 40;

export function cellsOf(line: string): readonly string[] {
  const text = line.trim();
  const cells: string[] = [];
  let cell = '';
  for (let at = text.startsWith('|') ? 1 : 0; at < text.length; at += 1) {
    const character = text[at] ?? '';
    if (character === '\\' && text[at + 1] === '|') {
      cell += '|';
      at += 1;
    } else if (character === '|') {
      cells.push(cell.trim());
      cell = '';
    } else {
      cell += character;
    }
  }
  if (cell.trim() !== '') cells.push(cell.trim());
  return cells;
}

function alignmentOf(cell: string): Alignment | undefined {
  if (!/^:?-+:?$/.test(cell)) return undefined;
  const isRight = cell.endsWith(':');
  if (cell.startsWith(':')) return isRight ? 'center' : 'left';
  return isRight ? 'right' : 'left';
}

export function alignmentsOf(line: string | undefined): readonly Alignment[] | undefined {
  if (line === undefined || !line.includes('-') || !/^[\s|:-]+$/.test(line)) return undefined;
  if (!line.includes('|') && !line.includes(':')) return undefined;
  const alignments = cellsOf(line).map(alignmentOf);
  return alignments.every((alignment) => alignment !== undefined) ? alignments : undefined;
}

export function headOf(line: string, next: string | undefined) {
  if (!line.includes('|')) return undefined;
  const alignments = alignmentsOf(next);
  if (alignments === undefined || alignments.length > mostColumns) return undefined;
  const header = cellsOf(line);
  return header.length === alignments.length ? { header, alignments } : undefined;
}
