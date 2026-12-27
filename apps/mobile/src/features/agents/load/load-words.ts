import { t } from '@lingui/core/macro';
import type { AgentLoadList, ComputerLoad, SessionLoad } from '@tsynapse/api';

import { limitShown, paused, unlimited } from './limit-words';

const memoryUnits = ['MB', 'GB', 'TB'] as const;
const step = 1024;
const all = 100;

export function percentShown(percent: number): string {
  if (percent <= 0) return '0%';
  return percent < 1 ? '<1%' : `${Math.min(all, Math.round(percent))}%`;
}

export function memoryShown(bytes: number): string {
  let unit = 0;
  let amount = Math.max(0, bytes) / step ** 2;
  while (amount >= step - 0.5 && unit < memoryUnits.length - 1) {
    amount /= step;
    unit += 1;
  }
  const digits = unit > 0 && amount < 10 ? 1 : 0;
  return `${amount.toFixed(digits)} ${memoryUnits[unit] ?? 'MB'}`;
}

type Part = { readonly percent: number; readonly shown: string };
export type Division = Readonly<Record<'agents' | 'others' | 'free', Part>>;

export function processorDivision({ processor: { agents, others } }: ComputerLoad): Division {
  const part = (percent: number) => ({ percent, shown: percentShown(percent) });
  return { agents: part(agents), others: part(others), free: part(all - agents - others) };
}

export function memoryDivision({ memory: { total, agents, others } }: ComputerLoad): Division {
  const part = (bytes: number) => ({
    percent: total > 0 ? (all * Math.max(0, bytes)) / total : 0,
    shown: memoryShown(bytes),
  });
  return { agents: part(agents), others: part(others), free: part(total - agents - others) };
}

export type Taken = {
  readonly nodeId: string;
  readonly processor: number;
  readonly memory: number;
  readonly limit?: number;
};

export function takenBy(
  { items }: Pick<AgentLoadList, 'items'>,
  isMeant: (session: SessionLoad) => boolean = () => true,
): readonly Taken[] {
  const taken = items.flatMap(({ nodeId, sessions, limit }) => {
    const meant = sessions.filter(isMeant);
    if (meant.length === 0) return [];
    return [
      {
        nodeId,
        processor: meant.reduce((sum, { processor }) => sum + processor, 0),
        memory: meant.reduce((sum, { memory }) => sum + memory, 0),
        ...(limit && !limit.problem ? { limit: limit.percent } : {}),
      },
    ];
  });
  return taken.sort((left, right) => right.processor - left.processor);
}

const namedAtMost = 2;

export function takenShown(taken: readonly Taken[], nameOf: (nodeId: string) => string): string {
  const named = taken
    .slice(0, namedAtMost)
    .map(
      ({ nodeId, processor }) =>
        t`${{ percentShown: percentShown(processor) }} of ${{ name: nameOf(nodeId) }}`,
    );
  const more = taken.length - named.length;
  return [...named, ...(more > 0 ? [t`${more} more`] : [])].join(', ');
}

export function takenInFull(
  { processor, memory, limit = unlimited }: Taken,
  name?: string,
): string {
  const holds = limit > paused && limit < unlimited;
  return [
    name ? t`${{ percentShown: percentShown(processor) }} of ${name}` : percentShown(processor),
    memoryShown(memory),
    ...(holds ? [t`limit ${{ limitShown: limitShown(limit) }}`] : []),
  ].join(' · ');
}
