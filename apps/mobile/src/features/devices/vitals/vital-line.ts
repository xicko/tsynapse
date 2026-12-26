import type { VitalHistory, VitalMinute } from '@tsynapse/api';
import type { Point } from '@tsynapse/ui/content/thin-line';

const minute = 60_000;
const longestStep = 1.5 * minute;
const wholePercent = 100;
const quietNetwork = 100_000;

const ranges = {
  processor: { low: 0, high: wholePercent },
  memory: { low: 0, high: wholePercent },
  temperature: { low: 20, high: wholePercent },
  network: { low: 0, high: quietNetwork },
} as const;

export type VitalPart = keyof typeof ranges;

function valueOf(part: VitalPart, one: VitalMinute): number | undefined {
  if (part === 'temperature') return one.temperature;
  if (part !== 'network') {
    const percent = one[part];
    return percent === undefined ? undefined : Math.min(wholePercent, percent);
  }
  const { receivedPerSecond, sentPerSecond } = one;
  if (receivedPerSecond === undefined || sentPerSecond === undefined) return undefined;
  return receivedPerSecond + sentPerSecond;
}

export function lineOf(part: VitalPart, { from, until, items }: VitalHistory) {
  const points: readonly Point[] = items.map((one) => ({
    at: Date.parse(one.minute),
    value: valueOf(part, one),
  }));
  return {
    points,
    from: Date.parse(from),
    until: Date.parse(until),
    longestStep,
    ...ranges[part],
  };
}
