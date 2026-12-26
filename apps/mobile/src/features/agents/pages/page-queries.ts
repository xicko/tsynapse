import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

export function usePage(pageId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.page(pageId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-pages/{pageId}', { params: { path: { pageId } }, signal })),
    staleTime: Infinity,
  });
}

export function usePageAt(sessionId: string, address: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: agentKeys.pageAt(sessionId, address),
    queryFn: async ({ signal }) => {
      const page = await unwrap(
        api.POST('/agent-sessions/{sessionId}/pages', {
          params: { path: { sessionId } },
          body: { address },
          signal,
        }),
      );
      queryClient.setQueryData(agentKeys.page(page.id), page);
      return page;
    },
    gcTime: 0,
    staleTime: 0,
  });
}
