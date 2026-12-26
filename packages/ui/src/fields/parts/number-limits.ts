import { withoutNoise, writeNumber } from './number-text';

export type NumberLimits = {
  readonly least: number;
  readonly most: number;
  readonly step: number;
};

export function rangeInWords({ least, most }: NumberLimits): string | undefined {
  const hasLeast = Number.isFinite(least);
  const hasMost = Number.isFinite(most);
  if (hasLeast && hasMost) return `From ${writeNumber(least)} to ${writeNumber(most)}`;
  if (hasLeast) return `At least ${writeNumber(least)}`;
  return hasMost ? `At most ${writeNumber(most)}` : undefined;
}

export function problemOfNumber(value: number, limits: NumberLimits): string | undefined {
  if (value < limits.least || value > limits.most) return rangeInWords(limits);
  const isWhole = Number.isInteger(value) || !Number.isInteger(limits.step);
  return isWhole ? undefined : 'A whole number';
}

function onAStep(value: number, up: boolean, { step }: NumberLimits): number {
  if (!Number.isInteger(step)) return value;
  return up ? Math.floor(value) : Math.ceil(value);
}

export function movedBy(steps: number, value: number | undefined, limits: NumberLimits): number {
  const { least, most, step } = limits;
  if (value === undefined) return Math.min(most, Math.max(least, 0));
  const wanted = onAStep(value, steps > 0, limits) + steps * step;
  return Math.min(most, Math.max(least, withoutNoise(wanted)));
}
