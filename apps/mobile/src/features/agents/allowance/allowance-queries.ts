import { useHub } from '@/hub/hub-session';

import { agentKeys } from '../keys';
import { useSessionChange } from '../sessions/session-queries';

import { asBody, type AllowanceChoice } from './allowance-words';

export function useChangeAllowance(sessionId: string) {
  const { api } = useHub();
  const params = { path: { sessionId } };
  return useSessionChange({
    sessionId,
    mutationKey: agentKeys.allowance(sessionId),
    mutationFn: async (allowance: AllowanceChoice) => {
      const body = asBody(allowance);
      if (body) await api.PUT('/agent-sessions/{sessionId}/allowance', { params, body });
      else await api.DELETE('/agent-sessions/{sessionId}/allowance', { params });
    },
  });
}
