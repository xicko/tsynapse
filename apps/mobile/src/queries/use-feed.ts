import { useMutation, useQuery, useQueryClient, type QueryKey } from '@tanstack/react-query';
import { useEffect, useRef, type RefObject } from 'react';
import type { FlatList } from 'react-native';

import { isWorthRetrying } from '@/hub/failure';

import { feedItems, joinNewest, olderCursor, type Feed, type FeedItem } from './feed-pages';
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

export type FeedView<Item> = {
  readonly list: RefObject<FlatList<Item> | null>;
  readonly items: readonly Item[] | undefined;
  readonly waiting: number;
  readonly late: number;
  readonly error: Error | null;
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
}: FeedOptions<Item>): FeedView<Item> {
  const queryClient = useQueryClient();
  const list = useRef<FlatList<Item>>(null);
  const keepsOlder = useRef(false);
  const mayLackLateItems = useRef(false);
  const readFeed = () => queryClient.getQueryData<Feed<Item>>(queryKey);
  const appendOlder = (cursor: string, page: Page<Item>) => {
    const feed = readFeed();
    if (!feed || olderCursor(feed) !== cursor) return false;
    queryClient.setQueryData<Feed<Item>>(queryKey, { pages: [...feed.pages, page] });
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
  });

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

  const { items, waiting, late, reading, followScroll, release } = useHeldItems(newest.data);
  const { refetch } = newest;

  useEffect(() => {
    keepsOlder.current = reading;
    if (!reading && mayLackLateItems.current) void refetch();
  }, [reading, refetch]);

  return {
    list,
    items,
    waiting,
    late,
    error: newest.error,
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
