import { t } from '@lingui/core/macro';
import { useQueries, useQuery, useQueryClient, queryOptions } from '@tanstack/react-query';
import type { Api, Node } from '@tsynapse/api';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { terminalKeys } from '../keys';

const lastsFor = 5 * 60_000;

const watchOptions = (api: Api, nodeId: Node['id']) =>
  queryOptions({
    queryKey: terminalKeys.watch(nodeId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-watches/{nodeId}', { params: { path: { nodeId } }, signal })),
    staleTime: lastsFor,
    retry: false,
  });

export function useAgentWatch(nodeId: Node['id'], enabled: boolean) {
  const { api } = useHub();
  return useQuery({ ...watchOptions(api, nodeId), enabled }).data;
}

export function useSilentComputers(nodeIds: readonly Node['id'][]): readonly Node['id'][] {
  const { api } = useHub();
  const watches = useQueries({ queries: nodeIds.map((nodeId) => watchOptions(api, nodeId)) });
  return nodeIds.filter((_, index) => {
    const watch = watches[index]?.data;
    return watch?.available && (!watch.on || watch.silent?.length) && !watch.unreadable;
  });
}

export function useChangeAgentWatch(name: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: ['terminals', 'change-watch', name],
    mutationFn: async ({ nodeId, on }: { readonly nodeId: Node['id']; readonly on: boolean }) => {
      const path = { nodeId };
      const watch = await unwrap(
        api.PUT('/agent-watches/{nodeId}', { params: { path }, body: { on } }),
      );
      queryClient.setQueryData(watchOptions(api, nodeId).queryKey, watch);
    },
    onError: (error) => showFailure(t`Could not change it on ${name}`, error),
  });
}
