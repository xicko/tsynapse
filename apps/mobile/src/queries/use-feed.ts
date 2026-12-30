import {
  hashKey,
  keepPreviousData,
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryKey,
} from '@tanstack/react-query';
import { useEffect, useRef, useState, type RefObject } from 'react';

import { isWorthRetrying } from '@/hub/failure';

import { feedItems, joinNewest, olderCursor, type Feed, type FeedItem } from './feed-pages';
import type { FeedScroller } from './feed-rows-props';
import type { Page } from './pages';
import type { QueryState } from './query-view';
import { useHeldItems } from './use-held-items';

const mostCatchUpPages = 10;
const olderRetries = 2;

type FeedOptions<Item> = {
  readonly queryKey: QueryKey;
  readonly fetchPage: (cursor: string | undefined, signal?: AbortSignal) => Promise<Page<Item>>;
  readonly itemsComeLate?: boolean;
};

export function feedOptions<Item extends FeedItem>({ queryKey, ...rest }: FeedOptions<Item>) {
  return { ...rest, queryKey: queryOptions<Feed<Item>>({ queryKey }).queryKey };
}

export type FeedView<Item> = {
  readonly list: RefObject<FeedScroller | null>;
  readonly listId: string;
  readonly items: readonly Item[] | undefined;
  readonly changing: boolean;
  readonly waiting: number;
  readonly late: number;
  readonly error: Error | null;
  readonly errorUpdateCount: number;
  readonly dataUpdatedAt: number;
  readonly refetch: QueryState<readonly Item[]>['refetch'];
  readonly followScroll: (offset: number) => void;
  readonly showNewest: () => void;
  readonly loadOlder: () => void;
  readonly loadingOlder: boolean;
  readonly olderFailed: boolean;
};

export function useFeed<Item extends FeedItem>({
  queryKey,
  fetchPage,
  itemsComeLate = false,
}: ReturnType<typeof feedOptions<Item>>): FeedView<Item> {
  const queryClient = useQueryClient();
  const listId = hashKey(queryKey);
  const list = useRef<FeedScroller>(null);
  const keepsOlder = useRef(false);
  const mayLackLateItems = useRef(false);
  const readFeed = () => queryClient.getQueryData(queryKey);
  const appendOlder = (cursor: string, page: Page<Item>) => {
    const feed = readFeed();
    if (!feed || olderCursor(feed) !== cursor) return false;
    queryClient.setQueryData(queryKey, { pages: [...feed.pages, page] });
    return true;
  };

  const newest = useQuery({
    queryKey,
    queryFn: async ({ signal }): Promise<Feed<Item>> => {
      const pages = [await fetchPage(undefined, signal)];
      mayLackLateItems.current = itemsComeLate && keepsOlder.current;
      while (keepsOlder.current && pages.length < mostCatchUpPages) {
        const known = readFeed();
        const joined = known ? joinNewest(pages, known) : { pages };
        if (joined) return joined;
        pages.push(await fetchPage(olderCursor({ pages }), signal));
      }
      return { pages };
    },
    select: feedItems,
    placeholderData: keepPreviousData,
  });

  const [shownId, setShownId] = useState(listId);
  if (shownId !== listId && !newest.isPlaceholderData) setShownId(listId);

  const olderKey = [...queryKey, 'older'];
  const older = useMutation({
    mutationKey: olderKey,
    mutationFn: async () => {
      for (let cursor = olderCursor(readFeed()); cursor; cursor = olderCursor(readFeed())) {
        const page = await fetchPage(cursor);
        if (appendOlder(cursor, page)) return;
      }
    },
    retry: (failures, error) => failures < olderRetries && isWorthRetrying(error),
  });

  const { items, waiting, late, reading, followScroll, release } = useHeldItems(
    newest.data,
    shownId,
  );
  const { refetch } = newest;

  useEffect(() => {
    keepsOlder.current = reading;
    if (!reading && mayLackLateItems.current) void refetch();
  }, [reading, refetch]);

  return {
    list,
    listId: shownId,
    items,
    changing: newest.isPlaceholderData,
    waiting,
    late,
    error: newest.error,
    errorUpdateCount: newest.errorUpdateCount,
    dataUpdatedAt: newest.dataUpdatedAt,
    refetch,
    followScroll,
    showNewest: () => {
      release();
      list.current?.scrollToOffset({ offset: 0, animated: false });
    },
    loadOlder: () => {
      const running = queryClient.isMutating({ mutationKey: olderKey, exact: true }) > 0;
      if (olderCursor(readFeed()) && !running) older.mutate();
    },
    loadingOlder: older.isPending,
    olderFailed: older.isError,
  };
}
