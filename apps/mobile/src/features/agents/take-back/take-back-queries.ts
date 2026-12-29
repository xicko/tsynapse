import type { Api } from '@tsynapse/api';
import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';

const pathOf = (whole: boolean) =>
  whole ? '/agent-sessions/{sessionId}/take-all-back' : '/agent-sessions/{sessionId}/take-back';

const lookOptions = (api: Api, sessionId: string, whole: boolean) =>
  queryOptions({
    queryKey: agentKeys.takeTurnBackLook(sessionId, whole),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET(pathOf(whole), {
          params: { path: { sessionId } },
          signal,
        }),
      ),
  });

export function useTakeBackLook(sessionId: string, whole: boolean) {
  const { api } = useHub();
  return useQuery({
    ...lookOptions(api, sessionId, whole),
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
}

export function useTakeTurnBack(sessionId: string, whole: boolean) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.takeTurnBack(sessionId),
    mutationFn: (state: string) =>
      unwrap(
        api.POST(pathOf(whole), {
          params: { path: { sessionId } },
          body: { state },
        }),
      ),
    onSuccess: (answer) => {
      if (!answer.takenBack) {
        queryClient.setQueryData(lookOptions(api, sessionId, whole).queryKey, answer);
      }
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: agentKeys.changes(sessionId) }),
  });
}
