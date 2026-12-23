const shortest = 256 << 10;
const first = 512 << 10;
const longest = 32 << 20;
const wantedTime = 1_500;

export type Pace = {
  readonly next: (remaining: number) => number;
  readonly took: (bytes: number, milliseconds: number) => void;
  readonly slowDown: () => void;
};

export function createPace(limit = longest): Pace {
  const most = Math.min(longest, limit);
  let size = Math.min(first, most);
  const change = (wanted: number) => {
    size = Math.round(Math.min(most, Math.max(Math.min(shortest, most), wanted)));
  };
  return {
    next: (remaining) => Math.min(size, remaining),
    took: (bytes, milliseconds) => {
      if (bytes < size && milliseconds < wantedTime) return;
      const wanted = (bytes * wantedTime) / Math.max(1, milliseconds);
      change(Math.min(size * 2, Math.max(size / 2, wanted)));
    },
    slowDown: () => change(size / 2),
  };
}
