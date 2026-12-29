import { useInfiniteQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';

import { agentKeys } from '../keys';

import { sessionFilterQuery, type SessionFilter } from './session-filter';

const goesOnFrom = (before: unknown, text: string): boolean =>
  typeof before === 'string' && (text.startsWith(before) || before.startsWith(text));

export function useSessionSearch(text: string, filter: SessionFilter) {
  const { api } = useHub();
  const chosen = sessionFilterQuery(filter);
  const version = JSON.stringify(chosen);
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: agentKeys.search(text, chosen),
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/agent-search', {
            params: { query: { ...(text ? { search: text } : {}), ...chosen, cursor } },
            signal,
          }),
        ),
    }),
    placeholderData: (found, before) =>
      goesOnFrom(before?.queryKey.at(-1), text) &&
      JSON.stringify(before?.queryKey.at(-2)) === version
        ? found
        : undefined,
    enabled: text !== '' || version !== '{}',
  });
}
