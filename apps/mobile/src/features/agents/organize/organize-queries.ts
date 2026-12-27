import type { AgentSession, ChangeSessionInputBody } from '@tsynapse/api';
import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';

import { removeBubble } from '../bubbles/open-bubble';
import { agentKeys } from '../keys';
import { sessionOptions } from '../sessions/session-options';

export function useArchivedSessions() {
  const { api } = useHub();
  return useInfiniteQuery(
    pagedQueryOptions({
      queryKey: agentKeys.archivedSessions,
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/agent-sessions', {
            params: { query: { order: 'updated', archived: true, cursor } },
            signal,
          }),
        ),
    }),
  );
}

export function useOrganizeSession({ id: sessionId }: Pick<AgentSession, 'id'>) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: agentKeys.organize(sessionId),
    mutationFn: (body: ChangeSessionInputBody) =>
      unwrap(api.PATCH('/agent-sessions/{sessionId}', { params: { path: { sessionId } }, body })),
    onSuccess: (session) => {
      if (session.archived) removeBubble(sessionId, false);
      queryClient.setQueryData(sessionOptions(api, sessionId).queryKey, session);
    },
    onSettled: () => {
      for (const queryKey of [agentKeys.sessions, agentKeys.searches, agentKeys.allArtifacts]) {
        void queryClient.invalidateQueries({ queryKey });
      }
    },
  });
}
