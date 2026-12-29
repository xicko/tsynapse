import { t } from '@lingui/core/macro';
import type { AgentSession, ChangeSessionInputBody } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

import { useProject } from './project-queries';

type Move = { readonly before: AgentSession; readonly name?: string; readonly replaced?: string };

export function useUndoMove(session: AgentSession) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { data: project } = useProject(session.moved ? session.projectId : undefined);
  const change = (sessionId: string, body: ChangeSessionInputBody) =>
    unwrap(api.PATCH('/agent-sessions/{sessionId}', { params: { path: { sessionId } }, body }));
  const { mutateAsync } = useMutation({
    mutationKey: agentKeys.undoMove(session.id),
    mutationFn: async ({ before, name, replaced }: Move) => {
      const { id, moved, projectId = '', role } = before;
      await change(id, { projectId: moved ? projectId : '', ...(role ? { role } : {}) }).catch(
        (error: unknown) => {
          if (!isMissing(error) || !name) throw error;
          return change(id, { newProject: name });
        },
      );
      if (replaced) await change(replaced, { role: 'manager' });
    },
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.sessions });
      void queryClient.invalidateQueries({ queryKey: agentKeys.openSessions });
    },
  });
  const move: Move = { before: session, ...(project ? { name: project.name } : {}) };
  return (replaced?: string) => ({
    label: t`Undo`,
    onPress: () =>
      void mutateAsync({ ...move, ...(replaced ? { replaced } : {}) }).then(
        () => showToast({ title: t`Moved back` }),
        (error: unknown) => showFailure(t`Not moved back`, error),
      ),
  });
}
