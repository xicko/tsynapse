import type { AgentSession } from '@tsynapse/api';

import { useComputers } from '../use-computers';

export function useAsker({ nodeId }: AgentSession) {
  const computers = useComputers();
  const computer = computers.get(nodeId);
  return {
    computer,
    name: computers.nameOf(nodeId),
    isLoading: computers.loading,
    isUnknown: !computer && !computers.loading,
    isAway: computer?.connected === false,
    lookAgain: computers.refetch,
  };
}

export type Asker = ReturnType<typeof useAsker>;

export function whyItCannotHear({ name, isLoading, isUnknown, isAway }: Asker): string | undefined {
  if (isLoading) return 'Looking up which computer asks…';
  if (isUnknown) return 'Without the computer it cannot be answered.';
  return isAway ? `${name} is not connected and cannot hear an answer.` : undefined;
}
