import type { Api } from '@tsynapse/api';
import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';

export type Target = { readonly sessionId: string; readonly sequence: number };

const lookOptions = (api: Api, { sessionId, sequence }: Target) =>
  queryOptions({
    queryKey: agentKeys.rewindLook(sessionId, sequence),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/rewinds/{sequence}', {
          params: { path: { sessionId, sequence } },
          signal,
        }),
      ),
  });

export function useRewindLook(target: Target, enabled: boolean) {
  const { api } = useHub();
  return useQuery({
    ...lookOptions(api, target),
    enabled,
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
}

export function useRewind(target: Target) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { sessionId, sequence } = target;
  return useSingleMutation({
    mutationKey: agentKeys.rewind(sessionId),
    mutationFn: (filesState: string | undefined) =>
      unwrap(
        api.POST('/agent-sessions/{sessionId}/rewinds', {
          params: { path: { sessionId } },
          body: { sequence, ...(filesState ? { filesState } : {}) },
        }),
      ),
    onSuccess: (answer) => {
      if (!answer.rewound) queryClient.setQueryData(lookOptions(api, target).queryKey, answer);
    },
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: agentKeys.session(sessionId) }),
        queryClient.invalidateQueries({ queryKey: agentKeys.sessions }),
        queryClient.invalidateQueries({ queryKey: agentKeys.changes(sessionId) }),
      ]),
  });
}
