import type { AgentEvent, Api } from '@tsynapse/api';
import { useEffect } from 'react';
import {
  queryOptions,
  useInfiniteQuery,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

import type { TimelineSource } from './timeline-sources';

export const openingSize = 50;
export const earlierSize = 200;
export const catchUpSize = 500;
export const mostEvents = 600;
export const keptEvents = 200;
const checkInterval = 5_000;
const earlierKeptFor = 60_000;

type Timeline = {
  readonly before: number;
  readonly removed: number;
  readonly events: readonly AgentEvent[];
};

const timelineAt = ({ keyFrom }: Pick<TimelineSource, 'keyFrom'>, from: number | undefined) =>
  queryOptions<Timeline>({ queryKey: keyFrom(from) });

type Reader = {
  readonly api: Api;
  readonly source: TimelineSource;
  readonly signal: AbortSignal;
  readonly from: number | undefined;
};

async function readEvents({ api, source, signal }: Reader, after: number, limit: number) {
  const { items } = await source.read(api, { after, limit, steps: 'short' }, signal);
  return items;
}

function lookAt({ api, source, signal }: Reader) {
  return source.look(api, signal);
}

async function openAtTheEnd(reader: Reader): Promise<Timeline> {
  return open({ ...reader, from: undefined });
}

async function open(reader: Reader): Promise<Timeline> {
  const { lastSequence, removedThrough: removed = 0 } = await lookAt(reader);
  const { from = lastSequence - openingSize + 1 } = reader;
  const before = Math.max(removed, from - 1);
  return { before, removed, events: await readEvents(reader, before, catchUpSize) };
}

function endOf({ before, events }: Timeline): number {
  return events.at(-1)?.sequence ?? before;
}

function isFull({ events }: Timeline, from: number | undefined): boolean {
  return events.length >= (from === undefined ? mostEvents : catchUpSize);
}

function newestOf({ before, removed, events }: Timeline, most = keptEvents): Timeline {
  const kept = events.slice(-most);
  return { before: before + events.length - kept.length, removed, events: kept };
}

async function catchUp(
  queryClient: QueryClient,
  reader: Reader,
  isFollowing: () => boolean,
): Promise<Timeline> {
  const { queryKey } = timelineAt(reader.source, reader.from);
  let timeline = queryClient.getQueryData(queryKey);
  if (!timeline) {
    timeline = await open(reader);
    if (timeline.events.length < catchUpSize) return timeline;
  }
  while (isFollowing() || !isFull(timeline, reader.from)) {
    const news = await readEvents(reader, endOf(timeline), catchUpSize);
    if (news.length > 0) timeline = { ...timeline, events: [...timeline.events, ...news] };
    if (isFollowing() && isFull(timeline, reader.from)) timeline = newestOf(timeline);
    if (news.length < catchUpSize) return timeline;
    if (isFollowing() && (await lookAt(reader)).lastSequence - endOf(timeline) > mostEvents) {
      timeline = await openAtTheEnd(reader);
    }
    queryClient.setQueryData(queryKey, timeline);
  }
  return timeline;
}

function useNewestEvents(
  source: TimelineSource,
  isFollowing: () => boolean,
  from: number | undefined,
) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    ...timelineAt(source, from),
    queryFn: ({ signal }) => catchUp(queryClient, { api, source, signal, from }, isFollowing),
    structuralSharing: false,
    refetchOnMount: 'always',
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

function useEarlierEvents(source: TimelineSource, before: number, removed: number) {
  const { api } = useHub();
  return useInfiniteQuery({
    queryKey: agentKeys.earlierEvents(source.id, before),
    queryFn: async ({ pageParam, signal }) => {
      const after = Math.max(removed, pageParam - earlierSize);
      const events = await readEvents(
        { api, source, signal, from: undefined },
        after,
        pageParam - after,
      );
      return { before: after, events };
    },
    initialPageParam: before,
    getNextPageParam: (page) => (page.before > removed ? page.before : undefined),
    enabled: false,
    gcTime: earlierKeptFor,
    staleTime: 'static',
    structuralSharing: false,
  });
}

function useSmallAfterwards({ id, keyFrom }: TimelineSource, from: number | undefined) {
  const queryClient = useQueryClient();
  useEffect(
    () => () => {
      queryClient.removeQueries({ queryKey: agentKeys.allEarlierEvents(id) });
      if (from !== undefined) return;
      queryClient.setQueryData(
        timelineAt({ keyFrom }, from).queryKey,
        (timeline) => timeline && newestOf(timeline, openingSize),
      );
    },
    [queryClient, id, keyFrom, from],
  );
}

export function useTimeline(source: TimelineSource, isFollowing: () => boolean, from?: number) {
  const queryClient = useQueryClient();
  useSmallAfterwards(source, from);
  const newest = useNewestEvents(source, isFollowing, from);
  const { before = 0, removed = 0 } = newest.data ?? {};
  const earlier = useEarlierEvents(source, before, removed);
  const pages = [...(earlier.data?.pages ?? [])].reverse();
  return {
    newest,
    caughtUp: newest.isFetchedAfterMount && newest.error === null,
    full: newest.data !== undefined && isFull(newest.data, from),
    events: [...pages.flatMap((page) => page.events), ...(newest.data?.events ?? [])],
    pageStarts: [...pages.map((page) => page.before + 1), before + 1],
    earlier: {
      available: earlier.data ? earlier.hasNextPage : before > removed,
      removed: removed > 0,
      loading: earlier.isFetching,
      failed: earlier.isError,
      loaded: earlier.data !== undefined,
      load: () => void earlier.fetchNextPage({ cancelRefetch: false }),
      forget: () =>
        void queryClient.resetQueries({
          queryKey: agentKeys.earlierEvents(source.id, before),
          exact: true,
        }),
    },
  };
}

export type LoadedTimeline = ReturnType<typeof useTimeline>;
export type EarlierEvents = LoadedTimeline['earlier'];
