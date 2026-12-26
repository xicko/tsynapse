import type { Node } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

const lastsFor = 60_000;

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
