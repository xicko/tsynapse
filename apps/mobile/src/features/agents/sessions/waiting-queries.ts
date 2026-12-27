import { t } from '@lingui/core/macro';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const checkInterval = 5_000;

export function useWaitingMessages(sessionId: string) {
  const { api } = useHub();
  const query = useQuery({
    queryKey: agentKeys.waitingMessages(sessionId),
    queryFn: ({ signal }) => {
      const params = { path: { sessionId } };
      return unwrap(api.GET('/agent-sessions/{sessionId}/messages', { params, signal }));
    },
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
  useTellMissing(query, t`waiting messages`);
  return query;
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
