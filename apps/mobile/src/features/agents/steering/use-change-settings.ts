import type { ChangeAgentSettingsInputBody } from '@tsynapse/api';

import { useHub } from '@/hub/hub-session';

import { agentKeys } from '../keys';
import { useSessionChange } from '../sessions/session-queries';

export function useChangeSettings(sessionId: string) {
  const { api } = useHub();
  return useSessionChange({
    sessionId,
    mutationKey: agentKeys.settings(sessionId),
    mutationFn: (body: ChangeAgentSettingsInputBody) =>
      api.PATCH('/agent-sessions/{sessionId}/settings', { params: { path: { sessionId } }, body }),
  });
}
