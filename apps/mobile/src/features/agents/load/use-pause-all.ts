import type { AgentLoadLimitList } from '@tsynapse/api';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { asSentence } from '../left-out';
import { useComputers } from '../use-computers';

import { useLoadLimits, withChanged } from './limit-queries';

const outdated = 'It runs an older version of tsynapse. Limits for each computer work.';

export function usePauseAll() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { nameOf } = useComputers();
  const { data: limits } = useLoadLimits();
  const paused = (limits?.items ?? []).filter(({ pausedAt }) => pausedAt !== undefined);
  const isPaused = paused.length > 0;
  const { mutate, isPending } = useMutation({
    mutationKey: agentKeys.pauseAll,
    mutationFn: (pauses: boolean) =>
      unwrap(pauses ? api.PUT('/agent-pause') : api.DELETE('/agent-pause')),
    onSuccess: ({ items }) => {
      queryClient.setQueryData<AgentLoadLimitList>(agentKeys.loadLimits, (list) =>
        withChanged(list, items),
      );
      for (const { nodeId, problem } of items) {
        if (problem) {
          showToast({ title: nameOf(nodeId), message: asSentence(problem), tone: 'error' });
        }
      }
    },
    onError: (error) =>
      showToast(
        isMissing(error)
          ? { title: 'The hub needs an update', message: outdated, tone: 'error' }
          : { title: 'Nothing changed', message: failureMessage(error), tone: 'error' },
      ),
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.loadLimits });
      void queryClient.invalidateQueries({ queryKey: agentKeys.load });
    },
  });
  return { paused, isPaused, isPending, change: () => mutate(!isPaused) };
}
