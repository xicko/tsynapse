export function useGrowingField(_text: string, limit?: number, room = Infinity): object {
  const tallest = Math.min(limit ?? Infinity, room);
  return { numberOfLines: undefined, ...(Number.isFinite(tallest) ? { maxH: tallest } : {}) };
}
