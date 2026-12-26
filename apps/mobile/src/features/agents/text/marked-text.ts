const mark = /^> ?/;
const heldMention = /(^|\s)\\@/g;

export function withoutMarks(text: string): string | undefined {
  const lines = text.split('\n');
  if (!lines.every((line) => mark.test(line))) return undefined;
  return lines
    .map((line) => line.replace(mark, '').replace(heldMention, '$1@'))
    .join('\n')
    .trim();
}
