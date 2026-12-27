type Range = readonly [first: number, last: number];

const newline = 0x0a;
const carriageReturn = 0x0d;
const joiner = 0x200d;
const emojiStyle = 0xfe0f;
const keycap = 0x20e3;

const hiddenRanges: readonly Range[] = [
  [0x00, 0x08],
  [0x0b, 0x1f],
  [0x7f, 0xa0],
  [0xad, 0xad],
  [0x034f, 0x034f],
  [0x0600, 0x0605],
  [0x061c, 0x061c],
  [0x06dd, 0x06dd],
  [0x070f, 0x070f],
  [0x0890, 0x0891],
  [0x08e2, 0x08e2],
  [0x115f, 0x1160],
  [0x1680, 0x1680],
  [0x17b4, 0x17b5],
  [0x180b, 0x180f],
  [0x2000, 0x200f],
  [0x2028, 0x202f],
  [0x205f, 0x206f],
  [0x2800, 0x2800],
  [0x3000, 0x3000],
  [0x3164, 0x3164],
  [0xd800, 0xf8ff],
  [0xfe00, 0xfe0f],
  [0xfeff, 0xfeff],
  [0xffa0, 0xffa0],
  [0xfff0, 0xfffb],
  [0x110bd, 0x110bd],
  [0x110cd, 0x110cd],
  [0x13430, 0x1343f],
  [0x1bca0, 0x1bca3],
  [0x1d173, 0x1d17a],
  [0xe0000, 0x10ffff],
];

const keycapRanges: readonly Range[] = [
  [0x23, 0x23],
  [0x2a, 0x2a],
  [0x30, 0x39],
];

const emojiRanges: readonly Range[] = [
  [0xa9, 0xa9],
  [0xae, 0xae],
  [0x203c, 0x203c],
  [0x2049, 0x2049],
  [0x2122, 0x2122],
  [0x2139, 0x2139],
  [0x2194, 0x2199],
  [0x21a9, 0x21aa],
  [0x231a, 0x231b],
  [0x2328, 0x2328],
  [0x23cf, 0x23cf],
  [0x23e9, 0x23f3],
  [0x23f8, 0x23fa],
  [0x24c2, 0x24c2],
  [0x25aa, 0x25ab],
  [0x25b6, 0x25b6],
  [0x25c0, 0x25c0],
  [0x25fb, 0x25fe],
  [0x2600, 0x27bf],
  [0x2934, 0x2935],
  [0x2b05, 0x2b07],
  [0x2b1b, 0x2b1c],
  [0x2b50, 0x2b50],
  [0x2b55, 0x2b55],
  [0x3030, 0x3030],
  [0x303d, 0x303d],
  [0x3297, 0x3297],
  [0x3299, 0x3299],
  [0x1f000, 0x1faff],
];

const unusual = /[^\n\t -~]/gu;
const otherLineEnds = /\r\n?|[\u2028\u2029]/g;
const otherSpaces = /[\u00a0\u1680\u2000-\u200a\u202f\u205f\u3000]/g;

function isIn(ranges: readonly Range[], codePoint: number): boolean {
  return ranges.some(([first, last]) => codePoint >= first && codePoint <= last);
}

function codePointBefore(text: string, index: number): number {
  const low = text.charCodeAt(index - 1);
  const isLowSurrogate = low >= 0xdc00 && low <= 0xdfff;
  return (isLowSurrogate ? text.codePointAt(index - 2) : low) ?? 0;
}

function belongsToEmoji(text: string, index: number, codePoint: number): boolean {
  if (index === 0) return false;
  const before = codePointBefore(text, index);
  const after = text.codePointAt(index + 1) ?? 0;
  if (codePoint === emojiStyle) {
    return isIn(emojiRanges, before) || (isIn(keycapRanges, before) && after === keycap);
  }
  if (codePoint !== joiner) return false;
  const joined = before === emojiStyle ? codePointBefore(text, index - 1) : before;
  return isIn(emojiRanges, joined) && isIn(emojiRanges, after);
}

function replaceHidden(text: string, instead: (codePoint: number) => string): string {
  return text.replace(unusual, (character, index: number) => {
    const codePoint = character.codePointAt(0) ?? 0;
    if (codePoint === carriageReturn && text.charCodeAt(index + 1) === newline) return '';
    if (!isIn(hiddenRanges, codePoint) || belongsToEmoji(text, index, codePoint)) return character;
    return instead(codePoint);
  });
}

export function revealHidden(text: string): string {
  return replaceHidden(
    text,
    (codePoint) => `\\u{${codePoint.toString(16).toUpperCase().padStart(4, '0')}}`,
  );
}

export function removeHidden(text: string): string {
  const spaced = text.replace(otherLineEnds, '\n').replace(otherSpaces, ' ');
  return replaceHidden(spaced, () => '');
}

type FoldLimit = { readonly lines: number; readonly characters: number };

export type FoldedText = {
  readonly shown: string;
  readonly hiddenLines: number;
  readonly hiddenCharacters: number;
};

function endOfLine(text: string, lines: number): number {
  let end = -1;
  for (let line = 0; line < lines; line += 1) {
    end = text.indexOf('\n', end + 1);
    if (end === -1) return text.length;
  }
  return end;
}

function countLines(text: string): number {
  let count = 1;
  for (let at = text.indexOf('\n'); at !== -1; at = text.indexOf('\n', at + 1)) count += 1;
  return count;
}

export function fold(text: string, { lines, characters }: FoldLimit): FoldedText {
  let end = Math.min(endOfLine(text, lines), characters);
  const last = text.charCodeAt(end - 1);
  if (end < text.length && last >= 0xd800 && last <= 0xdbff) end -= 1;
  const shown = text.slice(0, end);
  return {
    shown,
    hiddenLines: end === text.length ? 0 : countLines(text) - countLines(shown),
    hiddenCharacters: text.length - end,
  };
}
