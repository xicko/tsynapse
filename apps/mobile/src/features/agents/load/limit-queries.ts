import type { AgentLoadLimitList } from '@tsynapse/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const listInterval = 15_000;

export function useLoadLimits() {
  const { api } = useHub();
  const interval = usePollingWithoutEvents(listInterval);
  return useQuery({
    queryKey: agentKeys.loadLimits,
    queryFn: ({ signal }) => unwrap(api.GET('/agent-load-limits', { signal })),
    refetchInterval: (query) => (isMissing(query.state.error) ? false : interval),
  });
}

export type LimitChoice = { readonly percent?: number };

export function useChooseLoadLimit(nodeId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { mutate, isPending, variables, data, error } = useMutation({
    mutationKey: agentKeys.setLoadLimit(nodeId),
    scope: { id: agentKeys.setLoadLimit(nodeId).join('/') },
    mutationFn: (body: LimitChoice) =>
      unwrap(api.PUT('/agent-load-limits/{nodeId}', { params: { path: { nodeId } }, body })),
    onSuccess: ({ percent, changedAt }) => {
      const chosen = percent === undefined ? { nodeId, changedAt } : { nodeId, percent, changedAt };
      queryClient.setQueryData<AgentLoadLimitList>(agentKeys.loadLimits, (list) => ({
        items: [...(list?.items ?? []).filter((limit) => limit.nodeId !== nodeId), chosen],
      }));
    },
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.loadLimits });
      void queryClient.invalidateQueries({ queryKey: agentKeys.load });
    },
  });
  return { choose: mutate, wanted: isPending ? variables : undefined, told: data, error };
}
