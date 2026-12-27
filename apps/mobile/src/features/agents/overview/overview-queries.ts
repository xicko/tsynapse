import { ApiError, type AgentSession, type Api } from '@tsynapse/api';
import { queryOptions, useInfiniteQuery, useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';

import { allPages } from '../all-pages';
import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const pageSize = 100;
const checkInterval = 15_000;
const runningStates = ['waiting', 'working', 'starting'] as const;

type Asked = 'at_work' | (typeof runningStates)[number];

const isUnknownToHub = (error: unknown) => error instanceof ApiError && error.status === 422;

const runningSessionsOptions = (api: Api) =>
  queryOptions({
    queryKey: agentKeys.runningSessions,
    queryFn: async ({ signal }) => {
      const inState = (state: Asked) =>
        allPages((cursor) =>
          unwrap(
            api.GET('/agent-sessions', {
              params: { query: { state, limit: pageSize, cursor } },
              signal,
            }),
          ),
        );
      try {
        return await inState('at_work');
      } catch (error) {
        if (!isUnknownToHub(error)) throw error;
        return (await Promise.all(runningStates.map(inState))).flat();
      }
    },
  });

export function useRunningSessions(enabled = true) {
  const { api } = useHub();
  return useQuery({
    ...runningSessionsOptions(api),
    enabled,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

export const isAtWork = ({ state }: Pick<AgentSession, 'state'>) =>
  state === 'working' || state === 'starting';

export function useAgentsAtWork(nodeId: string): number {
  const { api } = useHub();
  const { data = 0 } = useQuery({
    ...runningSessionsOptions(api),
    select: (sessions) =>
      sessions.filter((session) => session.nodeId === nodeId && isAtWork(session)).length,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
  return data;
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
