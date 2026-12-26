import type { VitalMinute } from '@tsynapse/api';

const minute = 60_000;
const longestStep = 1.5 * minute;
const wholePercent = 100;
const coolest = 20;
const quietNetwork = 100_000;

export type VitalPart = 'processor' | 'memory' | 'temperature' | 'network';

type Scale = { readonly low: number; readonly high: number };

type Frame = {
  readonly from: number;
  readonly until: number;
  readonly width: number;
  readonly height: number;
  readonly edge: number;
};

export function valueOf(part: VitalPart, one: VitalMinute): number | undefined {
  if (part !== 'network') return one[part];
  const { receivedPerSecond, sentPerSecond } = one;
  if (receivedPerSecond === undefined || sentPerSecond === undefined) return undefined;
  return receivedPerSecond + sentPerSecond;
}

function scaleOf(part: VitalPart, values: readonly number[]): Scale {
  if (part === 'network') return { low: 0, high: Math.max(quietNetwork, ...values) };
  if (part === 'temperature') return { low: coolest, high: Math.max(wholePercent, ...values) };
  return { low: 0, high: wholePercent };
}

export function lineOf(
  part: VitalPart,
  minutes: readonly VitalMinute[],
  { from, until, width, height, edge }: Frame,
): string {
  const known = minutes.flatMap((one) => {
    const value = valueOf(part, one);
    return value === undefined ? [] : [{ at: Date.parse(one.minute), value }];
  });
  const { low, high } = scaleOf(
    part,
    known.map(({ value }) => value),
  );
  const room = height - 2 * edge;
  const across = (at: number) => edge + ((at - from) / (until - from)) * (width - 2 * edge);
  const down = (value: number) =>
    edge + room * (1 - (Math.min(high, Math.max(low, value)) - low) / (high - low));
  return known
    .map(({ at, value }, index) => {
      const before = known[index - 1];
      const place = `${across(at).toFixed(1)} ${down(value).toFixed(1)}`;
      return before && at - before.at <= longestStep ? `L${place}` : `M${place}h0.01`;
    })
    .join('');
}
