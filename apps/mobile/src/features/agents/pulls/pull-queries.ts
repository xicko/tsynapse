import { t } from '@lingui/core/macro';
import type {
  AgentOpenPullRequest,
  AgentPullRequestAnswer,
  AgentPullRequestList,
} from '@tsynapse/api';
import {
  keepPreviousData,
  queryOptions,
  useInfiniteQuery,
  useQuery,
  type InfiniteData,
} from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { savedAnswer } from '@/saved/saved-queries';

import { agentKeys } from '../keys';

import { keepKnown, notAnswered } from './keep-known';
import { stillNew } from './read-before';

const pageSize = 30;
const aDay = 24 * 60 * 60_000;
const anHour = 60 * 60_000;
const whileItMoves = 30_000;

type Cursor = string | undefined;
type Pages = InfiniteData<AgentPullRequestList, Cursor>;
type OnePull = { readonly projectId: string; readonly number: number };

const listKey = (projectId: string) =>
  queryOptions<Pages>({ queryKey: agentKeys.pulls(projectId) }).queryKey;
const pullKey = ({ projectId, number }: OnePull) =>
  queryOptions<AgentPullRequestAnswer>({ queryKey: agentKeys.pull(projectId, number) }).queryKey;

function joined({ pages }: Pages): AgentPullRequestList {
  const [first, ...others] = pages;
  if (!first) return { items: [], total: 0 };
  return { ...first, items: [first, ...others].flatMap(({ items }) => items) };
}

const isRunning = (pull: AgentOpenPullRequest | undefined): boolean =>
  (pull?.checks.running ?? 0) > 0;

const isAnyRunning = (pages: readonly AgentPullRequestList[] = []): boolean =>
  pages.some(({ items }) => items.some(isRunning));

type Wish = { readonly enabled?: boolean; readonly follows?: boolean };

export function useOpenPulls(projectId: string, { enabled = true, follows }: Wish = {}) {
  const { api } = useHub();
  const before = () => savedAnswer(listKey(projectId));
  return useInfiniteQuery({
    queryKey: listKey(projectId),
    queryFn: async ({ client, pageParam: cursor, signal }) => {
      const page = await unwrap(
        api.GET('/agent-projects/{projectId}/pull-requests', {
          params: { path: { projectId }, query: { limit: pageSize, cursor } },
          signal,
        }),
      );
      if (cursor && page.obstacle) throw notAnswered(t`GitHub did not send the next page.`);
      return keepKnown(page, client.getQueryData(listKey(projectId))?.pages[0]);
    },
    initialData: () => before()?.data as Pages | undefined,
    initialDataUpdatedAt: () => before()?.updatedAt,
    initialPageParam: undefined as Cursor,
    getNextPageParam: ({ nextCursor }) => nextCursor,
    select: joined,
    enabled,
    staleTime: stillNew,
    gcTime: aDay,
    subscribed: follows ?? true,
    refetchInterval: ({ state: { data } }) =>
      follows && isAnyRunning(data?.pages) ? whileItMoves : false,
    retry: false,
  });
}

export function usePull({ projectId, number }: OnePull, { follows }: Wish = {}) {
  const { api } = useHub();
  const before = () => savedAnswer(pullKey({ projectId, number }));
  return useQuery({
    queryKey: pullKey({ projectId, number }),
    queryFn: async ({ client, signal }) => {
      const answer = await unwrap(
        api.GET('/agent-projects/{projectId}/pull-requests/{number}', {
          params: { path: { projectId, number } },
          signal,
        }),
      );
      return keepKnown(answer, client.getQueryData(pullKey({ projectId, number })));
    },
    initialData: () => before()?.data as AgentPullRequestAnswer | undefined,
    initialDataUpdatedAt: () => before()?.updatedAt,
    staleTime: stillNew,
    gcTime: aDay,
    subscribed: follows ?? true,
    refetchInterval: ({ state: { data } }) =>
      follows &&
      (data?.mergeWhenReady?.on || data?.repairByItself?.on || isRunning(data?.pullRequest))
        ? whileItMoves
        : false,
    retry: false,
  });
}

export function usePullFiles({ projectId, number }: OnePull, head: string | undefined) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.pullFiles(projectId, number, head ?? ''),
    queryFn: async ({ signal }) => {
      const files = await unwrap(
        api.GET('/agent-projects/{projectId}/pull-requests/{number}/files', {
          params: { path: { projectId, number } },
          signal,
        }),
      );
      if (files.obstacle) throw notAnswered(t`GitHub did not send the files.`);
      return files.items;
    },
    placeholderData: keepPreviousData,
    enabled: head !== undefined,
    staleTime: Infinity,
    gcTime: anHour,
    retry: false,
  });
}
