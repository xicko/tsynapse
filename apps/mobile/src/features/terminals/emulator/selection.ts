import type { IBufferLine, Terminal } from '@xterm/xterm';

export type Position = { readonly column: number; readonly row: number };
export type Span = { readonly start: number; readonly end: number };

const separators = ' \t()[]{}\'"`,;|<>';

function isWordCell(line: IBufferLine, column: number): boolean {
  const cell = line.getCell(column);
  if (!cell) return false;
  if (cell.getWidth() === 0) return true;
  const characters = cell.getChars();
  return characters !== '' && !separators.includes(characters);
}

export function wordAt(terminal: Terminal, { column, row }: Position): Span {
  const at = row * terminal.cols + column;
  const line = terminal.buffer.active.getLine(row);
  if (!line || !isWordCell(line, column)) return { start: at, end: at + 1 };
  let first = column;
  let last = column;
  while (first > 0 && isWordCell(line, first - 1)) first -= 1;
  while (last < terminal.cols - 1 && isWordCell(line, last + 1)) last += 1;
  return { start: at - (column - first), end: at + (last - column) + 1 };
}

export function selectSpan(terminal: Terminal, { start, end }: Span) {
  terminal.select(start % terminal.cols, Math.floor(start / terminal.cols), end - start);
}

export function keepSelection(terminal: Terminal, resize: () => void) {
  const { cols, buffer } = terminal;
  const kept = buffer.active.type === 'normal' ? terminal.getSelectionPosition() : undefined;
  resize();
  if (!kept || terminal.cols !== cols) return;
  const { start, end } = kept;
  selectSpan(terminal, { start: start.y * cols + start.x, end: end.y * cols + end.x });
}

export function extendTo(terminal: Terminal, word: Span, { column, row }: Position): Span {
  const at = row * terminal.cols + column;
  return { start: Math.min(word.start, at), end: Math.max(word.end, at + 1) };
}
