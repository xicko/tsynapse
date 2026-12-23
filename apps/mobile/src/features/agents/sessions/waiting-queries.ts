import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const checkInterval = 5_000;

export function useWaitingMessages(sessionId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.waitingMessages(sessionId),
    queryFn: async ({ signal }) => {
      const params = { path: { sessionId } };
      return (await unwrap(api.GET('/agent-sessions/{sessionId}/messages', { params, signal })))
        .items;
    },
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

export function useTakeBack(sessionId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.takeBack(sessionId),
    mutationFn: (messageId: string) =>
      api.DELETE('/agent-sessions/{sessionId}/messages/{messageId}', {
        params: { path: { sessionId, messageId } },
      }),
    onSettled: () =>
      void queryClient.invalidateQueries({ queryKey: agentKeys.waitingMessages(sessionId) }),
  });
}
