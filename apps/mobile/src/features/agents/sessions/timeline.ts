import type { AgentEvent, AgentSession, Api } from '@tsynapse/api';
import {
  useInfiniteQuery,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

export const openingSize = 50;
export const earlierSize = 200;
export const catchUpSize = 500;
export const mostEvents = 2_000;
export const keptEvents = 1_000;
const checkInterval = 5_000;
const earlierKeptFor = 60_000;

type Timeline = {
  readonly before: number;
  readonly removed: number;
  readonly events: readonly AgentEvent[];
};

type Reader = {
  readonly api: Api;
  readonly sessionId: string;
  readonly signal: AbortSignal;
  readonly from: number | undefined;
};

async function readEvents({ api, sessionId, signal }: Reader, after: number, limit: number) {
  const { items } = await unwrap(
    api.GET('/agent-sessions/{sessionId}/events', {
      params: { path: { sessionId }, query: { after, limit } },
      signal,
    }),
  );
  return items;
}

function sessionOf({ api, sessionId, signal }: Reader): Promise<AgentSession> {
  return unwrap(
    api.GET('/agent-sessions/{sessionId}', { params: { path: { sessionId } }, signal }),
  );
}

async function openAtTheEnd(reader: Reader): Promise<Timeline> {
  return open({ ...reader, from: undefined });
}

async function open(reader: Reader): Promise<Timeline> {
  const { lastSequence, removedThrough: removed = 0 } = await sessionOf(reader);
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

function keyOf(sessionId: string, from: number | undefined) {
  return from === undefined ? agentKeys.events(sessionId) : agentKeys.eventsFrom(sessionId, from);
}

function newestOf({ before, removed, events }: Timeline): Timeline {
  const kept = events.slice(-keptEvents);
  return { before: before + events.length - kept.length, removed, events: kept };
}

async function catchUp(
  queryClient: QueryClient,
  reader: Reader,
  isFollowing: () => boolean,
): Promise<Timeline> {
  const queryKey = keyOf(reader.sessionId, reader.from);
  let timeline = queryClient.getQueryData<Timeline>(queryKey);
  if (!timeline) {
    timeline = await open(reader);
    if (timeline.events.length < catchUpSize) return timeline;
  }
  while (isFollowing() || !isFull(timeline, reader.from)) {
    const news = await readEvents(reader, endOf(timeline), catchUpSize);
    if (news.length > 0) timeline = { ...timeline, events: [...timeline.events, ...news] };
    if (isFollowing() && isFull(timeline, reader.from)) timeline = newestOf(timeline);
    if (news.length < catchUpSize) return timeline;
    if (isFollowing() && (await sessionOf(reader)).lastSequence - endOf(timeline) > mostEvents) {
      timeline = await openAtTheEnd(reader);
    }
    queryClient.setQueryData(queryKey, timeline);
  }
  return timeline;
}

function useNewestEvents(sessionId: string, isFollowing: () => boolean, from: number | undefined) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: keyOf(sessionId, from),
    queryFn: ({ signal }) => catchUp(queryClient, { api, sessionId, signal, from }, isFollowing),
    structuralSharing: false,
    refetchOnMount: 'always',
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

function useEarlierEvents(sessionId: string, before: number, removed: number) {
  const { api } = useHub();
  return useInfiniteQuery({
    queryKey: agentKeys.earlierEvents(sessionId, before),
    queryFn: async ({ pageParam, signal }) => {
      const after = Math.max(removed, pageParam - earlierSize);
      const events = await readEvents(
        { api, sessionId, signal, from: undefined },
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

export function useTimeline(sessionId: string, isFollowing: () => boolean, from?: number) {
  const queryClient = useQueryClient();
  const newest = useNewestEvents(sessionId, isFollowing, from);
  const { before = 0, removed = 0 } = newest.data ?? {};
  const earlier = useEarlierEvents(sessionId, before, removed);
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
          queryKey: agentKeys.earlierEvents(sessionId, before),
          exact: true,
        }),
    },
  };
}

export type LoadedTimeline = ReturnType<typeof useTimeline>;
export type EarlierEvents = LoadedTimeline['earlier'];
