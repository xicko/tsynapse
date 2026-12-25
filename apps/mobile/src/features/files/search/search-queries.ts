import type { Node } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

const lastsFor = 60_000;

export const shortestSearch = 2;

export function useFileSearch(nodeId: Node['id'], words: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: ['file-search', nodeId, words],
    queryFn: ({ signal }) =>
      unwrap(api.GET('/file-search', { params: { query: { nodeId, query: words } }, signal })),
    staleTime: lastsFor,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    retry: false,
  });
}
