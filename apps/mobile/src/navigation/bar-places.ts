export const touchTarget = 44;
export const widestPlace = 96;
const usualPlace = 68;
const largestScale = 2;

export function placeWidth(room: number, count: number, fontScale: number): number {
  const usual = usualPlace * Math.min(largestScale, Math.max(1, fontScale));
  if (count * usual <= room) return Math.min(widestPlace, Math.floor(room / count));
  const whole = Math.max(1, Math.floor(room / usual - 0.5));
  return Math.floor(room / (whole + 0.5));
}

type View = { readonly offset: number; readonly room: number };

export function offsetToShow(
  index: number,
  { width, count, offset, room }: View & { readonly width: number; readonly count: number },
): number {
  const beside = width / 2;
  const start = index * width - beside;
  const end = (index + 1) * width + beside;
  const farthest = Math.max(0, count * width - room);
  const wanted = start < offset ? start : end > offset + room ? end - room : offset;
  return Math.min(farthest, Math.max(0, wanted));
}

export type Sides = { readonly before: boolean; readonly after: boolean };

export function sidesWithNotice(
  noticed: readonly number[],
  width: number,
  { offset, room }: View,
): Sides {
  const middles = noticed.map((index) => (index + 0.5) * width);
  return {
    before: middles.some((middle) => middle < offset),
    after: middles.some((middle) => middle > offset + room),
  };
}
