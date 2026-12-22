export const longestNote = 20_000;
export const shownLines = 14;

const shownCharacters = 900;

export function lengthOf(text: string): number {
  return Array.from(text).length;
}

export function isLong(body: string): boolean {
  return body.length > shownCharacters || body.split('\n').length > shownLines;
}

export function unsentPart(typed: string, sent: string): string {
  return typed.startsWith(sent) ? typed.slice(sent.length).trimStart() : typed;
}
