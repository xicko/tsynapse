const wantedSpan = 6_000;
const shortestSpan = 1_000;

type Sample = { readonly at: number; readonly bytes: number };

export type Speedometer = {
  readonly reached: (bytes: number) => number | undefined;
};

export function createSpeedometer(now: () => number = Date.now): Speedometer {
  let samples: readonly Sample[] = [];
  return {
    reached: (bytes) => {
      const at = now();
      const last = samples.at(-1);
      if (last && (bytes < last.bytes || at < last.at)) samples = [];
      samples = [...samples, { at, bytes }];
      const firstWanted = samples.findLastIndex((sample) => at - sample.at >= wantedSpan);
      samples = samples.slice(Math.max(0, firstWanted));
      const [first] = samples;
      if (!first || at - first.at < shortestSpan || bytes === first.bytes) return undefined;
      return Math.round(((bytes - first.bytes) * 1_000) / (at - first.at));
    },
  };
}
