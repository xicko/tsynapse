export type Token = {
  readonly kind: 'command' | 'file';
  readonly query: string;
  readonly start: number;
  readonly end: number;
};

export type Written = { readonly text: string; readonly caret: number };

const space = /\s/;
const mention = /^[([{"'`]*@/;

function wordAround(text: string, caret: number): readonly [start: number, end: number] {
  let start = Math.min(caret, text.length);
  let end = start;
  while (start > 0 && !space.test(text.charAt(start - 1))) start -= 1;
  while (end < text.length && !space.test(text.charAt(end))) end += 1;
  return [start, end];
}

export function tokenAt(text: string, caret: number): Token | undefined {
  const [first, end] = wordAround(text, caret);
  const word = text.slice(first, end);
  if (word.startsWith('/') && caret > first && text.slice(0, first).trim() === '') {
    return { kind: 'command', query: word.slice(1), start: first, end };
  }
  const start = first + (mention.exec(word)?.[0].length ?? 0) - 1;
  if (start < first || caret <= start) return undefined;
  return { kind: 'file', query: text.slice(start + 1, end).replace(/^"/, ''), start, end };
}

export function complete(text: string, { start, end }: Token, insert: string): Written {
  const rest = text.slice(end);
  const isApart = space.test(rest.charAt(0));
  const written = text.slice(0, start) + insert;
  return {
    text: `${written}${isApart ? '' : ' '}${rest}`,
    caret: written.length + (isApart && !rest.startsWith(' ') ? 0 : 1),
  };
}
