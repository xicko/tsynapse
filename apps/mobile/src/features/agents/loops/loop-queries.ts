import { useHub } from '@/hub/hub-session';

import { agentKeys } from '../keys';
import { useSessionChange } from '../sessions/session-queries';

export function useStopLoop(sessionId: string, loopId: string) {
  const { api } = useHub();
  return useSessionChange({
    sessionId,
    mutationKey: agentKeys.stopLoop(sessionId, loopId),
    mutationFn: () =>
      api.DELETE('/agent-sessions/{sessionId}/loops/{loopId}', {
        params: { path: { sessionId, loopId } },
      }),
  });
}
