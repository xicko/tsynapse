import type { Node } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const lastsFor = 60_000;
const checkInterval = 15_000;

export function useAgentFolders(nodeId: Node['id'], enabled = true) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.folders(nodeId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-folders', { params: { query: { nodeId } }, signal })),
    enabled,
    staleTime: lastsFor,
    retry: false,
  });
}

export function useNewFolders() {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.newFolders,
    queryFn: async ({ signal }) => {
      try {
        return (await unwrap(api.GET('/agent-new-folders', { signal }))).items;
      } catch (error) {
        if (isMissing(error)) return [];
        throw error;
      }
    },
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}
