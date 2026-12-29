import type { AgentProvider } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

const longestStart = 45_000;
const freshFor = 5 * 60_000;

type Place = Pick<AgentProvider, 'nodeId' | 'name'>;

export function useMcpServers({ nodeId, name }: Place) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.serversOf(nodeId, name),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-mcp-servers', {
          params: { query: { nodeId, provider: name } },
          fetch: hubFetchWithin(longestStart),
          signal,
        }),
      ),
    staleTime: freshFor,
    refetchOnReconnect: false,
    refetchOnWindowFocus: false,
    retry: false,
  });
}
