import type { Api } from '@tsynapse/api';
import { useInfiniteQuery, useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';

import { allPages } from '../all-pages';
import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const pageSize = 100;
const checkInterval = 15_000;
const runningStates = ['waiting', 'working', 'starting'] as const;

export function useRunningSessions(enabled = true) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.runningSessions,
    queryFn: async ({ signal }) => {
      const lists = await Promise.all(
        runningStates.map((state) =>
          allPages((cursor) =>
            unwrap(
              api.GET('/agent-sessions', {
                params: { query: { state, limit: pageSize, cursor } },
                signal,
              }),
            ),
          ),
        ),
      );
      return lists.flat();
    },
    enabled,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

export const recentSessionsOptions = (api: Api) =>
  pagedQueryOptions({
    queryKey: agentKeys.recentSessions,
    fetchPage: (cursor, signal) =>
      unwrap(
        api.GET('/agent-sessions', { params: { query: { order: 'updated', cursor } }, signal }),
      ),
  });

export function useRecentSessions(enabled = true) {
  const { api } = useHub();
  return useInfiniteQuery({
    ...recentSessionsOptions(api),
    enabled,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}
