import type { Api, EditMessageInputBody } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { useSessionChange } from '../sessions/session-queries';

export function useSendNow(sessionId: string) {
  const { api } = useHub();
  return useSessionChange({
    sessionId,
    mutationKey: agentKeys.sendNow(sessionId),
    mutationFn: (messageId: string) =>
      api.POST('/agent-sessions/{sessionId}/messages/{messageId}/send', {
        params: { path: { sessionId, messageId } },
      }),
  });
}

export function editMessage(
  api: Api,
  sessionId: string,
  messageId: string,
  body: EditMessageInputBody,
) {
  return api.PATCH('/agent-sessions/{sessionId}/messages/{messageId}', {
    params: { path: { sessionId, messageId } },
    body,
  });
}

export function useEditMessage(sessionId: string, messageId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.editMessage(messageId),
    mutationFn: (body: EditMessageInputBody) => editMessage(api, sessionId, messageId, body),
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: agentKeys.waitingMessages(sessionId) }),
  });
}
