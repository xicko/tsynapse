export type Widths = {
  readonly stays: number;
  readonly each: readonly number[];
  readonly more: number;
};

export function howManyFit({ stays, each, more }: Widths, room: number): number {
  const all = each.reduce((sum, width) => sum + width, stays);
  if (room === 0 || all <= room) return each.length;
  let used = stays + more;
  const first = each.findIndex((width) => {
    used += width;
    return used > room;
  });
  return first === -1 ? Math.max(0, each.length - 1) : first;
}
