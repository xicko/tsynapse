import { t } from '@lingui/core/macro';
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

export function whyItCannotHear({ isLoading, isUnknown }: Asker): string | undefined {
  if (isLoading) return t`Looking up which computer asks…`;
  return isUnknown ? t`Without the computer it cannot be answered.` : undefined;
}

export const goesOutLater = ({ name, isAway }: Asker): string | undefined =>
  isAway ? t`It is sent when ${name} is back.` : undefined;
