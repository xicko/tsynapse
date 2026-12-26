import { keepPreviousData, useInfiniteQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';

import { agentKeys } from '../keys';

export function useSessionSearch(text: string) {
  const { api } = useHub();
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: agentKeys.search(text),
      fetchPage: (cursor, signal) =>
        unwrap(api.GET('/agent-search', { params: { query: { search: text, cursor } }, signal })),
    }),
    placeholderData: keepPreviousData,
    enabled: text !== '',
  });
}
