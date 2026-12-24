const cutNotice = /^\d+ characters at the end of this request are not shown\.(?:\n|$)/;
const linesPerPart = 40;

export const doubleTap = 1_000;
export const reasonLimit = 1_000;

export function isCut(summary: string): boolean {
  return cutNotice.test(summary);
}

export function requestSize(summary: string): string | undefined {
  const lines = summary.split('\n').length;
  if (lines < 10 && summary.length < 800) return undefined;
  const characters = `${summary.length.toLocaleString('en')} characters`;
  return lines > 1 ? `${lines.toLocaleString('en')} lines, ${characters}` : characters;
}

export function inParts(summary: string): readonly string[] {
  const lines = summary.split('\n');
  const count = Math.ceil(lines.length / linesPerPart);
  return Array.from({ length: count }, (_, part) =>
    lines.slice(part * linesPerPart, (part + 1) * linesPerPart).join('\n'),
  );
}
