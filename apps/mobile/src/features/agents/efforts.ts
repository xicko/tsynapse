import type { AgentProvider } from '@tsynapse/api';

const effortNames: Readonly<Record<string, string>> = { xhigh: 'Extra high' };

export function effortName(effort: string): string {
  return effortNames[effort] ?? `${effort.charAt(0).toUpperCase()}${effort.slice(1)}`;
}

export function effortsFor(
  { models = [], efforts = [] }: Pick<AgentProvider, 'models' | 'efforts'>,
  model: string,
): readonly string[] {
  return models.find(({ id }) => id === model)?.efforts ?? efforts;
}

export function fittingEffort(effort: string, efforts: readonly string[]): string {
  if (effort === '' || efforts.length === 0 || efforts.includes(effort)) return effort;
  return efforts[efforts.length - 1] ?? effort;
}
