import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

const freshFor = 30_000;

export function useUnpushed(nodeId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.unpushedOn(nodeId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/unfinished-code', { params: { query: { nodeId } }, signal })),
    staleTime: freshFor,
    refetchOnWindowFocus: false,
    retry: false,
    meta: { hasNoEvents: true },
  });
}
