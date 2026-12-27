import type { AgentLoadLimit, AgentLoadLimitList } from '@tsynapse/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const listInterval = 15_000;

export function useLoadLimits() {
  const { api } = useHub();
  const interval = usePollingWithoutEvents(listInterval);
  const query = useQuery({
    queryKey: agentKeys.loadLimits,
    queryFn: ({ signal }) => unwrap(api.GET('/agent-load-limits', { signal })),
    refetchInterval: ({ state }) => (isMissing(state.error) ? false : interval),
  });
  useTellMissing(query, 'limits for agents');
  return query;
}

export function withChanged(
  list: AgentLoadLimitList | undefined,
  changed: readonly AgentLoadLimit[],
): AgentLoadLimitList {
  const ids = new Set(changed.map(({ nodeId }) => nodeId));
  return { items: [...(list?.items ?? []).filter(({ nodeId }) => !ids.has(nodeId)), ...changed] };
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
      queryClient.setQueryData<AgentLoadLimitList>(agentKeys.loadLimits, (list) =>
        withChanged(list, [chosen]),
      );
    },
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.loadLimits });
      void queryClient.invalidateQueries({ queryKey: agentKeys.load });
    },
  });
  return { choose: mutate, wanted: isPending ? variables : undefined, told: data, error };
}
