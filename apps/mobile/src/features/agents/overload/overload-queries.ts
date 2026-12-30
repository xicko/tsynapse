import type { AnswerOverloadInputBody } from '@tsynapse/api';

import { useHub } from '@/hub/hub-session';

import { agentKeys } from '../keys';
import { useSessionChange } from '../sessions/session-queries';

export type OverloadAnswer = AnswerOverloadInputBody;

export function useAnswerOverload(sessionId: string) {
  const { api } = useHub();
  return useSessionChange({
    sessionId,
    mutationKey: agentKeys.answerOverload(sessionId),
    mutationFn: (body: OverloadAnswer) =>
      api.POST('/agent-sessions/{sessionId}/overload', { params: { path: { sessionId } }, body }),
  });
}
