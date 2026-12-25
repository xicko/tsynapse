import type { AgentRoom } from '@tsynapse/api';

const nearlyFull = 80;

export function percentOf({ used, size }: AgentRoom): number {
  return size > 0 ? Math.min(100, Math.max(0, Math.round((used / size) * 100))) : 0;
}

export function isNearlyFull(percent: number): boolean {
  return percent >= nearlyFull;
}

const steps = [
  { size: 1_000_000_000, unit: 'B' },
  { size: 1_000_000, unit: 'M' },
  { size: 1_000, unit: 'k' },
] as const;

const nearlyNext = 0.9995;

export function inThousands(tokens: number): string {
  const step = steps.find(({ size }) => tokens >= size * nearlyNext);
  if (!step) return String(tokens);
  const count = tokens / step.size;
  const isRough = step.unit === 'k' || count >= 9.95;
  return `${isRough ? Math.round(count) : count.toFixed(1).replace('.0', '')}${step.unit}`;
}
