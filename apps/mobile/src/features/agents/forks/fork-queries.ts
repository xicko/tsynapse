import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { sessionOptions } from '../sessions/session-options';

export type Answer = { readonly sessionId: string; readonly sequence: number };

export function useForkPoint({ sessionId, sequence }: Answer, enabled: boolean) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.forkPoint(sessionId, sequence),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/fork-points/{sequence}', {
          params: { path: { sessionId, sequence } },
          signal,
        }),
      ),
    enabled,
  });
}

type FirstMessage = { readonly prompt: string; readonly key: string };

export function useFork({ sessionId, sequence }: Answer) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.fork(sessionId),
    mutationFn: ({ prompt, key }: FirstMessage) =>
      unwrap(
        api.POST('/agent-sessions/{sessionId}/forks', {
          params: { path: { sessionId }, header: { 'Idempotency-Key': key } },
          body: { sequence, prompt },
        }),
      ),
    onSuccess: (made) =>
      queryClient.setQueryData(sessionOptions(api, made.id).queryKey, made, { updatedAt: 0 }),
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.session(sessionId) });
      void queryClient.invalidateQueries({ queryKey: agentKeys.sessions });
    },
  });
}
