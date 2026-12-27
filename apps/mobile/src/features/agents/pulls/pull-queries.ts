import type { AgentPullRequestList } from '@tsynapse/api';
import { useInfiniteQuery, type InfiniteData } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

const pageSize = 30;
const knownFor = 30_000;
const whileChecksRun = 30_000;

type Cursor = string | undefined;

function joined({ pages }: InfiniteData<AgentPullRequestList, Cursor>): AgentPullRequestList {
  const [first, ...others] = pages;
  if (!first) return { items: [], total: 0 };
  return { ...first, items: [first, ...others].flatMap(({ items }) => items) };
}

const isAnyRunning = (pages: readonly AgentPullRequestList[] = []): boolean =>
  pages.some(({ items }) => items.some(({ checks }) => checks.running > 0));

type Wish = { readonly enabled?: boolean; readonly follows?: boolean };

export function useOpenPulls(projectId: string, { enabled = true, follows = false }: Wish = {}) {
  const { api } = useHub();
  return useInfiniteQuery({
    queryKey: agentKeys.pulls(projectId),
    queryFn: async ({ pageParam: cursor, signal }) => {
      const page = await unwrap(
        api.GET('/agent-projects/{projectId}/pull-requests', {
          params: { path: { projectId }, query: { limit: pageSize, cursor } },
          signal,
        }),
      );
      if (cursor && page.obstacle) throw new Error('GitHub did not send the next page.');
      return page;
    },
    initialPageParam: undefined as Cursor,
    getNextPageParam: ({ nextCursor }) => nextCursor,
    select: joined,
    enabled,
    staleTime: knownFor,
    refetchInterval: ({ state: { data } }) =>
      follows && isAnyRunning(data?.pages) ? whileChecksRun : false,
    retry: false,
  });
}
