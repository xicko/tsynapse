export const touchTarget = 44;
export const widestPlace = 96;
const narrowestPlace = 56;
const latinLetter = 6.2;
const cyrillicLetter = 7;
const cyrillic = /[\u0400-\u04ff]/;
const besideWord = 6;
const largestScale = 2;

type Widths = readonly number[];
type View = { readonly offset: number; readonly room: number };

const sum = (widths: Widths) => widths.reduce((total, width) => total + width, 0);
const startOf = (index: number, widths: Widths) => sum(widths.slice(0, index));
const middleOf = (index: number, widths: Widths) =>
  startOf(index, widths) + (widths[index] ?? 0) / 2;

const wordWidth = (word: string) =>
  word.length * (cyrillic.test(word) ? cyrillicLetter : latinLetter) + besideWord;

export function placeWidths(room: number, names: readonly string[], fontScale: number): Widths {
  const scale = Math.min(largestScale, Math.max(1, fontScale));
  const needed = names.map((name) => Math.max(narrowestPlace, wordWidth(name) * scale));
  const spare = room - sum(needed);
  if (spare >= 0) {
    const more = spare / names.length;
    return needed.map((width) => Math.floor(Math.max(width, Math.min(widestPlace, width + more))));
  }
  const cut = needed.findLastIndex((_, index) => index > 0 && middleOf(index, needed) <= room);
  const stretch = room / middleOf(Math.max(1, cut), needed);
  return needed.map((width) => width * Math.max(1, stretch));
}

export function offsetToShow(
  index: number,
  { widths, offset, room }: View & { readonly widths: Widths },
): number {
  const start = startOf(index, widths) - (widths[index - 1] ?? 0) / 2;
  const end = startOf(index + 1, widths) + (widths[index + 1] ?? 0) / 2;
  const farthest = Math.max(0, sum(widths) - room);
  const wanted = start < offset ? start : end > offset + room ? end - room : offset;
  return Math.min(farthest, Math.max(0, wanted));
}

export type Sides = { readonly before: boolean; readonly after: boolean };

export function sidesWithNotice(
  noticed: readonly number[],
  widths: Widths,
  { offset, room }: View,
): Sides {
  const middles = noticed.map((index) => middleOf(index, widths));
  return {
    before: middles.some((middle) => middle < offset),
    after: middles.some((middle) => middle > offset + room),
  };
}
