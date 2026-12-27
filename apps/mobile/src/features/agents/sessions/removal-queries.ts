import { t } from '@lingui/core/macro';
import { ApiError, type AgentSession } from '@tsynapse/api';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { withoutItem } from '@/queries/pages';

import { removeBubble } from '../bubbles/open-bubble';
import { agentKeys } from '../keys';
import { discard } from '../voice/dictation';

import { sessionDraft } from './session-draft';

export function useDeleteSession({ id: sessionId }: Pick<AgentSession, 'id'>) {
  const { api, hubUrl } = useHub();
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
      removeBubble(sessionId, true);
      discard(`${hubUrl}/${sessionDraft(sessionId)}`);
      for (const queryKey of [agentKeys.recentSessions, agentKeys.archivedSessions]) {
        queryClient.setQueriesData({ queryKey }, withoutItem(sessionId));
      }
      goOn?.();
      queryClient.removeQueries({ queryKey: agentKeys.session(sessionId) });
      queryClient.removeQueries({ queryKey: agentKeys.events(sessionId) });
      queryClient.removeQueries({ queryKey: agentKeys.helpers(sessionId) });
      queryClient.removeQueries({ queryKey: agentKeys.changes(sessionId) });
    },
    onError: (error) => showFailure(t`The session was not deleted`, error),
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.sessions });
      void queryClient.invalidateQueries({ queryKey: agentKeys.searches });
    },
  });
}
