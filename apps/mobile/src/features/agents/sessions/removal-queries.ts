import { ApiError, type AgentSession } from '@tsynapse/api';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { withoutItem } from '@/queries/pages';

import { agentKeys } from '../keys';

export function useKeepSession({ id: sessionId }: Pick<AgentSession, 'id'>) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: agentKeys.keep(sessionId),
    mutationFn: (kept: boolean) =>
      unwrap(
        api.PATCH('/agent-sessions/{sessionId}', {
          params: { path: { sessionId } },
          body: { kept },
        }),
      ),
    onSuccess: (session) => queryClient.setQueryData(agentKeys.session(sessionId), session),
    onError: (error) => showFailure('Not saved', error),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: agentKeys.sessions }),
  });
}

export function useDeleteSession({ id: sessionId }: Pick<AgentSession, 'id'>) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: agentKeys.remove(sessionId),
    mutationFn: async (_goOn: (() => void) | undefined) => {
      try {
        await api.DELETE('/agent-sessions/{sessionId}', { params: { path: { sessionId } } });
      } catch (error) {
        if (!(error instanceof ApiError) || error.status !== 404) throw error;
      }
    },
    onSuccess: (_, goOn) => {
      queryClient.setQueriesData({ queryKey: agentKeys.recentSessions }, withoutItem(sessionId));
      goOn?.();
      queryClient.removeQueries({ queryKey: agentKeys.session(sessionId) });
      queryClient.removeQueries({ queryKey: agentKeys.events(sessionId) });
      queryClient.removeQueries({ queryKey: agentKeys.changes(sessionId) });
    },
    onError: (error) => showFailure('The session was not deleted', error),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: agentKeys.sessions }),
  });
}
