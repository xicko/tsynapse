import type { AgentEvent, Api } from '@tsynapse/api';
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
const checkInterval = 5_000;

type Timeline = {
  readonly before: number;
  readonly events: readonly AgentEvent[];
};

type Reader = {
  readonly api: Api;
  readonly sessionId: string;
  readonly signal: AbortSignal;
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

async function openAtTheEnd({ api, sessionId, signal }: Reader): Promise<Timeline> {
  const { lastSequence } = await unwrap(
    api.GET('/agent-sessions/{sessionId}', { params: { path: { sessionId } }, signal }),
  );
  return { before: Math.max(0, lastSequence - openingSize), events: [] };
}

async function catchUp(queryClient: QueryClient, reader: Reader): Promise<Timeline> {
  const queryKey = agentKeys.events(reader.sessionId);
  let timeline = queryClient.getQueryData<Timeline>(queryKey) ?? (await openAtTheEnd(reader));
  for (;;) {
    const after = timeline.events.at(-1)?.sequence ?? timeline.before;
    const news = await readEvents(reader, after, catchUpSize);
    if (news.length > 0) timeline = { ...timeline, events: [...timeline.events, ...news] };
    if (news.length < catchUpSize) return timeline;
    queryClient.setQueryData(queryKey, timeline);
  }
}

function useNewestEvents(sessionId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: agentKeys.events(sessionId),
    queryFn: ({ signal }) => catchUp(queryClient, { api, sessionId, signal }),
    structuralSharing: false,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

function useEarlierEvents(sessionId: string, before: number) {
  const { api } = useHub();
  return useInfiniteQuery({
    queryKey: agentKeys.earlierEvents(sessionId, before),
    queryFn: async ({ pageParam, signal }) => {
      const after = Math.max(0, pageParam - earlierSize);
      const events = await readEvents({ api, sessionId, signal }, after, pageParam - after);
      return { before: after, events };
    },
    initialPageParam: before,
    getNextPageParam: (page) => page.before || undefined,
    enabled: false,
    staleTime: 'static',
    structuralSharing: false,
  });
}

export function useTimeline(sessionId: string) {
  const newest = useNewestEvents(sessionId);
  const before = newest.data?.before ?? 0;
  const earlier = useEarlierEvents(sessionId, before);
  const pages = [...(earlier.data?.pages ?? [])].reverse();
  return {
    newest,
    events: [...pages.flatMap((page) => page.events), ...(newest.data?.events ?? [])],
    earlier: {
      available: earlier.data ? earlier.hasNextPage : before > 0,
      loading: earlier.isFetching,
      failed: earlier.isError,
      load: () => void earlier.fetchNextPage({ cancelRefetch: false }),
    },
  };
}

export type EarlierEvents = ReturnType<typeof useTimeline>['earlier'];
