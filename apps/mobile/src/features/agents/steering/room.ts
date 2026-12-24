import type { AgentRoom } from '@tsynapse/api';

const nearlyFull = 80;

export function percentOf({ used, size }: AgentRoom): number {
  return size > 0 ? Math.min(100, Math.max(0, Math.round((used / size) * 100))) : 0;
}

export function isNearlyFull(percent: number): boolean {
  return percent >= nearlyFull;
}

export function inThousands(tokens: number): string {
  if (tokens < 1_000) return String(tokens);
  if (tokens < 1_000_000) return `${Math.round(tokens / 1_000)}k`;
  return `${(tokens / 1_000_000).toFixed(1).replace('.0', '')}M`;
}
