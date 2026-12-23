import type { Node } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

const lastsFor = 60_000;

export function useAgentFolders(nodeId: Node['id']) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.folders(nodeId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-folders', { params: { query: { nodeId } }, signal })),
    staleTime: lastsFor,
    retry: false,
  });
}
