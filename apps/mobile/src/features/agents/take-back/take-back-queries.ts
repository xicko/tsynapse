import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';

export function useTakeBackLook(sessionId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.takeTurnBackLook(sessionId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/take-back', {
          params: { path: { sessionId } },
          signal,
        }),
      ),
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
}

export function useTakeTurnBack(sessionId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.takeTurnBack(sessionId),
    mutationFn: (state: string) =>
      unwrap(
        api.POST('/agent-sessions/{sessionId}/take-back', {
          params: { path: { sessionId } },
          body: { state },
        }),
      ),
    onSuccess: (answer) => {
      if (!answer.takenBack) {
        queryClient.setQueryData(agentKeys.takeTurnBackLook(sessionId), answer);
      }
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: agentKeys.changes(sessionId) }),
  });
}
