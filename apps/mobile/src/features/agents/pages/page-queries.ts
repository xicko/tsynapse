import type { Api } from '@tsynapse/api';
import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

const pageOptions = (api: Api, pageId: string) =>
  queryOptions({
    queryKey: agentKeys.page(pageId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-pages/{pageId}', { params: { path: { pageId } }, signal })),
    staleTime: Infinity,
  });

export function usePage(pageId: string) {
  const { api } = useHub();
  return useQuery(pageOptions(api, pageId));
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
      queryClient.setQueryData(pageOptions(api, page.id).queryKey, page);
      return page;
    },
    gcTime: 0,
    staleTime: 0,
  });
}
