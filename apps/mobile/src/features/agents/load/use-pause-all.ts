import { t } from '@lingui/core/macro';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { hubNeedsUpdate } from '@/hub/needs-update';
import { unwrap } from '@/hub/unwrap';
import { useItemsOf } from '@/queries/items-of';

import { agentKeys } from '../keys';
import { asSentence } from '../left-out';
import { useComputers } from '../use-computers';

import { loadLimitsOptions, useLoadLimits, withChanged } from './limit-queries';
import { paused as still } from './limit-words';

export function usePauseAll() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { nameOf } = useComputers();
  const nodes = useItemsOf(useNodes(), t`computers`);
  const { data: { items: limits } = { items: [] } } = useLoadLimits();
  const paused = limits.filter(({ pausedAt }) => pausedAt !== undefined);
  const isPaused = paused.length > 0;
  const standing = new Set(
    limits.filter(({ percent }) => percent === still).map(({ nodeId }) => nodeId),
  );
  const goingOn = nodes
    .filter(
      ({ id, connected, capabilities }) =>
        isPaused && connected && capabilities.includes('agent') && !standing.has(id),
    )
    .map(({ displayName }) => displayName);
  const { mutate, isPending } = useMutation({
    mutationKey: agentKeys.pauseAll,
    mutationFn: (pauses: boolean) =>
      unwrap(pauses ? api.PUT('/agent-pause') : api.DELETE('/agent-pause')),
    onSuccess: ({ items }) => {
      queryClient.setQueryData(loadLimitsOptions(api).queryKey, (list) => withChanged(list, items));
      for (const { nodeId, problem } of items) {
        if (problem) {
          showToast({ title: nameOf(nodeId), message: asSentence(problem), tone: 'error' });
        }
      }
    },
    onError: (error) =>
      showToast(
        isMissing(error)
          ? { ...hubNeedsUpdate, tone: 'error' }
          : { title: t`Nothing changed`, message: failureMessage(error), tone: 'error' },
      ),
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.loadLimits });
      void queryClient.invalidateQueries({ queryKey: agentKeys.load });
    },
  });
  return { paused, isPaused, goingOn, isPending, change: () => mutate(!isPaused) };
}
