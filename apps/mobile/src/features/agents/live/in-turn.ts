import type { AgentSession } from '@tsynapse/api';

const inTurn: ReadonlySet<AgentSession['state']> = new Set(['starting', 'working', 'waiting']);

export function isInTurn({ state, continues }: AgentSession): boolean {
  return inTurn.has(state) && continues === undefined;
}
