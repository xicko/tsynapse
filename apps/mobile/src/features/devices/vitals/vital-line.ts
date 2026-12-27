import { t } from '@lingui/core/macro';
import type { VitalHistory, VitalMinute } from '@tsynapse/api';
import type { Line } from '@tsynapse/ui/content/line-chart';

const wholePercent = 100;
const quietNetwork = 100_000;
const oneStepMayBeShort = 1.5;

const ranges = {
  processor: { low: 0, high: wholePercent },
  memory: { low: 0, high: wholePercent },
  temperature: { low: 20, high: wholePercent },
  network: { low: 0, high: quietNetwork },
} as const;

export type VitalPart = keyof typeof ranges;

export type SteppedHistory = VitalHistory & { readonly step: number };

type Reading = { readonly name: string; readonly read: (one: VitalMinute) => number | undefined };

const percent = (value: number | undefined) =>
  value === undefined ? undefined : Math.min(wholePercent, value);

const readings: Record<VitalPart, readonly Reading[]> = {
  processor: [{ name: t`Processor`, read: ({ processor }) => percent(processor) }],
  memory: [{ name: t`Memory`, read: ({ memory }) => percent(memory) }],
  temperature: [{ name: t`Temperature`, read: ({ temperature }) => temperature }],
  network: [
    { name: t`Received`, read: ({ receivedPerSecond }) => receivedPerSecond },
    { name: t`Sent`, read: ({ sentPerSecond }) => sentPerSecond },
  ],
};

function sumOf(values: readonly (number | undefined)[]): number | undefined {
  return values.reduce(
    (sum, value) => (sum === undefined || value === undefined ? undefined : sum + value),
    0,
  );
}

function rangeOf(part: VitalPart, { from, until, step }: SteppedHistory) {
  return {
    from: Date.parse(from),
    until: Date.parse(until),
    longestStep: oneStepMayBeShort * step,
    ...ranges[part],
  };
}

export function lineOf(part: VitalPart, history: SteppedHistory) {
  const points = history.items.map((one) => ({
    at: Date.parse(one.minute),
    value: sumOf(readings[part].map(({ read }) => read(one))),
  }));
  return { points, ...rangeOf(part, history) };
}

export const wasMeasured = (part: VitalPart, history: SteppedHistory | undefined): boolean =>
  history !== undefined && lineOf(part, history).points.some(({ value }) => value !== undefined);

export function chartOf(part: VitalPart, history: SteppedHistory) {
  const lines: readonly Line[] = readings[part].map(({ name, read }) => ({
    name,
    points: history.items.map((one) => ({ at: Date.parse(one.minute), value: read(one) })),
  }));
  return { lines, ...rangeOf(part, history) };
}
