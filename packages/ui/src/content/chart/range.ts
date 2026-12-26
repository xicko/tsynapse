import type { Moment } from './points';

export type Range = {
  readonly from?: number | undefined;
  readonly until?: number | undefined;
  readonly low?: number | undefined;
  readonly high?: number | undefined;
  readonly longestStep?: number | undefined;
};

export type Size = { readonly width: number; readonly height: number; readonly edge: number };

export function endsOf(moments: readonly Moment[], range: Range) {
  const values = moments.flatMap((moment) => moment.values.filter((value) => value !== undefined));
  const low = range.low ?? values.reduce((least, value) => Math.min(least, value), 0);
  const most = values.reduce((highest, value) => Math.max(highest, value), range.high ?? low);
  const { from = moments[0]?.at ?? 0, until = moments.at(-1)?.at ?? 0 } = range;
  return { from, until, low, high: most > low ? most : low + 1 };
}
