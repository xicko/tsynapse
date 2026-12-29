import { useHub } from '@/hub/hub-session';

import { agentKeys } from '../keys';
import { useSessionChange } from '../sessions/session-queries';

export function useRemoveGoal(sessionId: string) {
  const { api } = useHub();
  return useSessionChange({
    sessionId,
    mutationKey: agentKeys.removeGoal(sessionId),
    mutationFn: (_goal: string) =>
      api.DELETE('/agent-sessions/{sessionId}/goal', { params: { path: { sessionId } } }),
  });
}
