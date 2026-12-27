import type { Node } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { deviceKeys } from '../keys';

const lookingLimit = 60_000;
const lastsFor = 60_000;
const whileWeighing = 3_000;

export function useLeftByAgents(nodeId: Node['id'], enabled: boolean) {
  const { api } = useHub();
  return useQuery({
    queryKey: deviceKeys.leftByAgents(nodeId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-leftovers', {
          params: { query: { nodeId } },
          fetch: hubFetchWithin(lookingLimit),
          signal,
        }),
      ),
    enabled,
    staleTime: lastsFor,
    refetchInterval: ({ state }) => (state.data?.weighing ? whileWeighing : false),
    retry: false,
  });
}
