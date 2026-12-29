import { t } from '@lingui/core/macro';
import type { ComputerVitals, GraphicsVitals } from '@tsynapse/api';

import { percentShown } from '@/features/agents/load/load-words';

import { memoryShown, notAvailable, type Words } from './vital-words';

function stateOf({ asleep, percent, memory }: GraphicsVitals): string | undefined {
  if (asleep) return t`Asleep`;
  const parts = [
    percent === undefined ? undefined : percentShown(percent),
    memory && memoryShown(memory),
  ].filter((part) => part !== undefined);
  return parts.length > 0 ? parts.join(', ') : undefined;
}

export function graphicsOf({ graphics = [] }: ComputerVitals): Words | undefined {
  const states = graphics.map((card) => ({ name: card.name, state: stateOf(card) }));
  if (!states.some(({ state }) => state)) return undefined;
  const lines = states.map(({ name, state = notAvailable }) => `${name}: ${state}`);
  const [only] = states;
  return {
    shown: states.length === 1 && only?.state ? only.state : lines.join('\n'),
    said: lines.join(', '),
  };
}
