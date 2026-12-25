import type { AgentLoadList, ComputerLoad } from '@tsynapse/api';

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

type Taken = { readonly nodeId: string; readonly processor: number; readonly memory: number };

export function takenBy(
  { items }: Pick<AgentLoadList, 'items'>,
  isMeant: (sessionId: string) => boolean = () => true,
): readonly Taken[] {
  return items.flatMap(({ nodeId, sessions }) => {
    const meant = sessions.filter(({ sessionId }) => isMeant(sessionId));
    if (meant.length === 0) return [];
    return [
      {
        nodeId,
        processor: meant.reduce((sum, { processor }) => sum + processor, 0),
        memory: meant.reduce((sum, { memory }) => sum + memory, 0),
      },
    ];
  });
}

const namedAtMost = 2;

export function takenShown(taken: readonly Taken[], nameOf: (nodeId: string) => string): string {
  const named = taken
    .slice(0, namedAtMost)
    .map(({ nodeId, processor }) => `${percentShown(processor)} of ${nameOf(nodeId)}`);
  const more = taken.length - named.length;
  return [...named, ...(more > 0 ? [`${more} more`] : [])].join(', ');
}
