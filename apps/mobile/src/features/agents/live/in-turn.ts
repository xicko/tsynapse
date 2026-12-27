import type { AgentSession } from '@tsynapse/api';

const inTurn: ReadonlySet<AgentSession['state']> = new Set(['starting', 'working', 'waiting']);

export const isAtWork = ({ state }: AgentSession): boolean => inTurn.has(state);

export function isInTurn(session: AgentSession): boolean {
  return isAtWork(session) && session.continues === undefined;
}
