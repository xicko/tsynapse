import type { Block, ListItem, TableRow } from './blocks';
import {
  closes,
  fenceOf,
  headingOf,
  indentOf,
  interrupts,
  isBlank,
  isQuoted,
  isRule,
  markerOf,
  unquoted,
  withSpaces,
  type Marker,
} from './lines';
import { cellsOf, headOf } from './tables';

const deepest = 8;
const codeIndent = 4;

type Found = { readonly block: Block; readonly next: number };

class Lines {
  readonly lines: readonly string[];
  private readonly starts: number[] = [];

  constructor(
    text: string,
    offset: number,
    readonly depth: number,
  ) {
    const lines = text.split('\n');
    let start = offset;
    for (const line of lines) {
      this.starts.push(start);
      start += line.length + 1;
    }
    this.lines = lines.map((line) => withSpaces(line.endsWith('\r') ? line.slice(0, -1) : line));
  }

  at(index: number): string {
    return this.lines[index] ?? '';
  }

  has(index: number): boolean {
    return index < this.lines.length;
  }

  place(from: number, next: number) {
    let end = next;
    while (end > from + 1 && isBlank(this.at(end - 1))) end -= 1;
    return { start: this.starts[from] ?? 0, source: this.lines.slice(from, end).join('\n') };
  }

  inside(content: readonly string[]): readonly Block[] {
    return blocksOf(new Lines(content.join('\n'), 0, this.depth + 1));
  }
}

function readFence(lines: Lines, from: number): Found | undefined {
  const line = lines.at(from);
  const fence = fenceOf(line);
  if (!fence) return undefined;
  const indent = indentOf(line);
  const content: string[] = [];
  let next = from + 1;
  while (lines.has(next) && !closes(lines.at(next), fence)) {
    const inside = lines.at(next);
    content.push(inside.slice(Math.min(indent, indentOf(inside))));
    next += 1;
  }
  const isClosed = lines.has(next);
  if (!isClosed && content.at(-1) === '') content.pop();
  next += isClosed ? 1 : 0;
  const start = lines.place(from, from + 1).start;
  const source = lines.lines.slice(from, next).join('\n');
  const text = content.join('\n');
  const block = {
    kind: 'code',
    start,
    source,
    language: fence.info,
    closed: isClosed,
    text,
  } as const;
  return { block, next };
}

function readIndentedCode(lines: Lines, from: number): Found | undefined {
  if (indentOf(lines.at(from)) < codeIndent) return undefined;
  let next = from;
  let end = from;
  while (lines.has(next)) {
    const line = lines.at(next);
    if (!isBlank(line) && indentOf(line) < codeIndent) break;
    next += 1;
    if (!isBlank(line)) end = next;
  }
  const text = lines.lines
    .slice(from, end)
    .map((line) => line.slice(codeIndent))
    .join('\n');
  return {
    block: { kind: 'code', ...lines.place(from, end), language: '', closed: true, text },
    next: end,
  };
}

function readHeading(lines: Lines, from: number): Found | undefined {
  const heading = headingOf(lines.at(from));
  if (!heading) return undefined;
  return { block: { kind: 'heading', ...lines.place(from, from + 1), ...heading }, next: from + 1 };
}

function readRule(lines: Lines, from: number): Found | undefined {
  if (!isRule(lines.at(from))) return undefined;
  return { block: { kind: 'rule', ...lines.place(from, from + 1) }, next: from + 1 };
}

function readQuote(lines: Lines, from: number): Found | undefined {
  let next = from;
  while (lines.has(next) && isQuoted(lines.at(next))) next += 1;
  if (next === from) return undefined;
  const blocks = lines.inside(lines.lines.slice(from, next).map(unquoted));
  return { block: { kind: 'quote', ...lines.place(from, next), blocks }, next };
}

function readTable(lines: Lines, from: number): Found | undefined {
  const head = lines.has(from + 1) ? headOf(lines.at(from), lines.at(from + 1)) : undefined;
  if (!head) return undefined;
  const rows: TableRow[] = [];
  let next = from + 2;
  while (lines.has(next) && !isBlank(lines.at(next)) && !interrupts(lines.at(next))) {
    const cells = cellsOf(lines.at(next));
    rows.push({
      ...lines.place(next, next + 1),
      cells: head.header.map((_, column) => cells[column] ?? ''),
    });
    next += 1;
  }
  return { block: { kind: 'table', ...lines.place(from, next), ...head, rows }, next };
}

function belongsToItem(lines: Lines, at: number, marker: Marker, last: string): boolean {
  const line = lines.at(at);
  if (indentOf(line) >= Math.min(marker.inside, marker.indent + 2)) return true;
  if (isBlank(last) || markerOf(line) || interrupts(line)) return false;
  return !headOf(line, lines.at(at + 1));
}

function readItem(lines: Lines, from: number, marker: Marker) {
  const content = [marker.content];
  let fence = fenceOf(marker.content);
  let next = from + 1;
  let end = next;
  for (; lines.has(next); next += 1) {
    const line = lines.at(next);
    if (!fence && !isBlank(line) && !belongsToItem(lines, next, marker, content.at(-1) ?? '')) {
      break;
    }
    const inside = line.slice(Math.min(marker.inside, indentOf(line)));
    content.push(inside);
    if (!isBlank(line)) end = next + 1;
    if (!fence) fence = fenceOf(inside);
    else if (closes(inside, fence)) fence = undefined;
  }
  content.length = end - from;
  return { content, next: end };
}

const task = /^\[([ xX])\](?: |$)/;

function itemOf(lines: Lines, from: number, next: number, content: string[]): ListItem {
  const [first = ''] = content;
  const box = task.exec(first);
  if (box) content[0] = first.slice(box[0].length);
  return {
    ...lines.place(from, next),
    done: box ? box[1] !== ' ' : undefined,
    blocks: lines.inside(content),
  };
}

function skipBlank(lines: Lines, from: number): number {
  let next = from;
  while (lines.has(next) && isBlank(lines.at(next))) next += 1;
  return next;
}

function readList(lines: Lines, from: number): Found | undefined {
  const opening = markerOf(lines.at(from));
  if (!opening || opening.indent >= codeIndent) return undefined;
  const items: ListItem[] = [];
  let next = from;
  let end = from;
  for (let marker: Marker | undefined = opening; marker;) {
    const read = readItem(lines, next, marker);
    items.push(itemOf(lines, next, read.next, read.content));
    end = read.next;
    next = skipBlank(lines, end);
    marker = lines.has(next) ? markerOf(lines.at(next)) : undefined;
    const isOrdered = marker?.number !== undefined;
    if (isOrdered !== (opening.number !== undefined)) marker = undefined;
  }
  return {
    block: { kind: 'list', ...lines.place(from, end), first: opening.number, items },
    next: end,
  };
}

function readParagraph(lines: Lines, from: number): Found {
  let next = from + 1;
  while (
    lines.has(next) &&
    !isBlank(lines.at(next)) &&
    !interrupts(lines.at(next)) &&
    !headOf(lines.at(next), lines.at(next + 1))
  ) {
    next += 1;
  }
  const text = lines.lines
    .slice(from, next)
    .map((line) => line.trim())
    .join('\n');
  return { block: { kind: 'paragraph', ...lines.place(from, next), text }, next };
}

const readers = [
  readFence,
  readIndentedCode,
  readHeading,
  readRule,
  readQuote,
  readTable,
  readList,
] as const;

function readBlock(lines: Lines, from: number): Found {
  if (lines.depth < deepest) {
    for (const read of readers) {
      const found = read(lines, from);
      if (found) return found;
    }
    return readParagraph(lines, from);
  }
  let next = from;
  while (lines.has(next) && !isBlank(lines.at(next))) next += 1;
  const place = lines.place(from, next);
  return { block: { kind: 'paragraph', ...place, text: place.source }, next };
}

function blocksOf(lines: Lines): readonly Block[] {
  const blocks: Block[] = [];
  for (let next = skipBlank(lines, 0); lines.has(next); next = skipBlank(lines, next)) {
    const found = readBlock(lines, next);
    blocks.push(found.block);
    next = found.next;
  }
  return blocks;
}

export function parseBlocks(text: string, offset = 0): readonly Block[] {
  return blocksOf(new Lines(text, offset, 0));
}
