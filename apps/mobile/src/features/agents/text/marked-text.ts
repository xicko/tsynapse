export type MarkedPart = { readonly text: string; readonly isQuoted: boolean };

const mark = /^> ?/;
const heldMention = /(^|\s)\\@/g;

export function markedParts(text: string): readonly MarkedPart[] {
  const opening = text.indexOf('\n\n');
  const parts: { lines: string[]; isQuoted: boolean }[] = [];
  for (const line of text.slice(opening === -1 ? 0 : opening).split('\n')) {
    const isQuoted = mark.test(line);
    const said = isQuoted ? line.replace(mark, '').replace(heldMention, '$1@') : line;
    const last = parts.at(-1);
    if (last?.isQuoted === isQuoted) last.lines.push(said);
    else parts.push({ lines: [said], isQuoted });
  }
  return parts
    .map(({ lines, isQuoted }) => ({ text: lines.join('\n').trim(), isQuoted }))
    .filter((part) => part.text !== '');
}
