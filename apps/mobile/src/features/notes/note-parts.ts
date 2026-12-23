export type NotePart = { readonly text: string; readonly link?: string };

const address = /https?:\/\/[^\s<>"`]+/gi;
const ending = /[.,;:!?…'’*]+$/;
const brackets = [
  ['(', ')'],
  ['[', ']'],
] as const;

const countOf = (text: string, mark: string) => text.split(mark).length - 1;

function withoutTheSentence(found: string): string {
  const text = found.replace(ending, '');
  const loose = brackets.some(
    ([open, close]) => text.endsWith(close) && countOf(text, close) > countOf(text, open),
  );
  return loose ? withoutTheSentence(text.slice(0, -1)) : text;
}

function targetOf(text: string): string | undefined {
  try {
    return new URL(text).href;
  } catch {
    return undefined;
  }
}

export function notePartsOf(body: string): readonly NotePart[] {
  const parts: NotePart[] = [];
  let done = 0;
  for (const match of body.matchAll(address)) {
    const text = withoutTheSentence(match[0]);
    const link = targetOf(text);
    if (link === undefined) continue;
    if (match.index > done) parts.push({ text: body.slice(done, match.index) });
    parts.push({ text, link });
    done = match.index + text.length;
  }
  return done < body.length ? [...parts, { text: body.slice(done) }] : parts;
}

export function linksOf(body: string): readonly string[] {
  return [...new Set(notePartsOf(body).flatMap(({ link }) => (link ? [link] : [])))];
}
