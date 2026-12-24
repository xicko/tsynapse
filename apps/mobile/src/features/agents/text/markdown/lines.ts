const tabWidth = 4;

export type Fence = { readonly mark: string; readonly length: number; readonly info: string };

export type Marker = {
  readonly indent: number;
  readonly inside: number;
  readonly number: number | undefined;
  readonly content: string;
};

export function withSpaces(line: string): string {
  if (!line.includes('\t')) return line;
  let at = 0;
  let spaces = 0;
  for (; at < line.length; at += 1) {
    if (line[at] === ' ') spaces += 1;
    else if (line[at] === '\t') spaces += tabWidth - (spaces % tabWidth);
    else break;
  }
  return ' '.repeat(spaces) + line.slice(at);
}

export function indentOf(line: string): number {
  let indent = 0;
  while (line[indent] === ' ') indent += 1;
  return indent;
}

export function isBlank(line: string): boolean {
  return line.trim() === '';
}

export function countOf(line: string, mark: string, from = 0): number {
  let end = from;
  while (line[end] === mark) end += 1;
  return end - from;
}

export function fenceOf(line: string): Fence | undefined {
  const from = indentOf(line);
  const mark = line[from];
  if (from >= tabWidth || (mark !== '`' && mark !== '~')) return undefined;
  const length = countOf(line, mark, from);
  if (length < 3) return undefined;
  const info = line.slice(from + length).trim();
  return mark === '`' && info.includes('`') ? undefined : { mark, length, info };
}

export function closes(line: string, { mark, length }: Fence): boolean {
  const from = indentOf(line);
  if (from >= tabWidth) return false;
  const marks = countOf(line, mark, from);
  return marks >= length && isBlank(line.slice(from + marks));
}

export function headingOf(line: string) {
  const from = indentOf(line);
  const level = countOf(line, '#', from);
  const next = line[from + level];
  if (from >= tabWidth || level < 1 || level > 6) return undefined;
  if (next !== undefined && next !== ' ') return undefined;
  const text = line.slice(from + level).trim();
  let end = text.length;
  while (text[end - 1] === '#') end -= 1;
  const isClosed = end < text.length && (end === 0 || text[end - 1] === ' ');
  return { level, text: isClosed ? text.slice(0, end).trimEnd() : text };
}

export function isRule(line: string): boolean {
  const from = indentOf(line);
  const mark = line[from];
  if (from >= tabWidth || (mark !== '-' && mark !== '*' && mark !== '_')) return false;
  let marks = 0;
  for (let at = from; at < line.length; at += 1) {
    if (line[at] === mark) marks += 1;
    else if (line[at] !== ' ') return false;
  }
  return marks >= 3;
}

export function isQuoted(line: string): boolean {
  const from = indentOf(line);
  return from < tabWidth && line[from] === '>';
}

export function unquoted(line: string): string {
  const from = indentOf(line) + 1;
  return line.slice(line[from] === ' ' ? from + 1 : from);
}

const bullets = '-*+';
const mostDigits = 9;

function markLength(line: string, from: number): number {
  const mark = line[from];
  if (mark === undefined) return 0;
  if (bullets.includes(mark)) return 1;
  let end = from;
  while (end - from <= mostDigits && line[end] !== undefined && /\d/.test(line[end] ?? '')) {
    end += 1;
  }
  const digits = end - from;
  if (digits < 1 || digits > mostDigits) return 0;
  return line[end] === '.' || line[end] === ')' ? digits + 1 : 0;
}

export function markerOf(line: string): Marker | undefined {
  const indent = indentOf(line);
  const length = markLength(line, indent);
  if (length === 0 || isRule(line)) return undefined;
  const end = indent + length;
  const rest = line.slice(end);
  if (rest !== '' && rest[0] !== ' ') return undefined;
  const space = indentOf(rest);
  const wide = isBlank(rest) || space > tabWidth ? 1 : space;
  return {
    indent,
    inside: end + wide,
    number: length === 1 ? undefined : Number(line.slice(indent, end - 1)),
    content: rest.slice(wide),
  };
}

export function interrupts(line: string): boolean {
  if (fenceOf(line) || headingOf(line) || isQuoted(line) || isRule(line)) return true;
  const marker = markerOf(line);
  return (
    marker !== undefined &&
    marker.indent < tabWidth &&
    !isBlank(marker.content) &&
    (marker.number === undefined || marker.number === 1)
  );
}
