import { t } from '@lingui/core/macro';
import type { AgentSession, Node } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';

const lastsFor = 60_000;

export function useAgentBranches(nodeId: Node['id'], directory: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.branches(nodeId, directory),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-branches', { params: { query: { nodeId, directory } }, signal })),
    staleTime: lastsFor,
    retry: false,
  });
}

export function useRemoveWorktree({ id: sessionId }: Pick<AgentSession, 'id'>) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.removeWorktree(sessionId),
    mutationFn: (force: boolean) =>
      unwrap(
        api.POST('/agent-sessions/{sessionId}/remove-worktree', {
          params: { path: { sessionId } },
          body: { force },
        }),
      ),
    onError: (error) => showFailure(t`The worktree was not removed`, error),
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: agentKeys.session(sessionId) }),
        queryClient.invalidateQueries({ queryKey: agentKeys.changes(sessionId) }),
      ]),
  });
}
