import type { Notification } from '@tsynapse/api';
import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import type { Feed } from '@/queries/feed-pages';
import type { Page } from '@/queries/pages';
import { feedOptions, useFeed } from '@/queries/use-feed';

import { joinHeld, type AnsweredPage } from './held-page';
import { notificationKeys } from './keys';
import type { FilterQuery } from './notification-filter';

const pageSize = 50;

export function useNotifications(filter: FilterQuery) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { queryKey } = queryOptions<Feed<Notification>>({
    queryKey: notificationKeys.list(filter),
  });
  return useFeed(
    feedOptions({
      queryKey,
      itemsComeLate: true,
      fetchPage: async (cursor, signal): Promise<Page<Notification>> => {
        const ask = (known?: string): Promise<AnsweredPage> =>
          unwrap(
            api.GET('/notifications', {
              params: { query: { ...filter, limit: pageSize, cursor, known } },
              signal,
            }),
          );
        if (cursor !== undefined) return ask();
        const held = queryClient.getQueryData(queryKey)?.pages[0];
        return joinHeld(await ask(held?.known), held) ?? ask();
      },
    }),
  );
}

export function useNotification(notificationId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: notificationKeys.detail(notificationId),
    queryFn: ({ signal }): Promise<Notification> =>
      unwrap(
        api.GET('/notifications/{notificationId}', {
          params: { path: { notificationId } },
          signal,
        }),
      ),
    initialData: () =>
      queryClient
        .getQueriesData<Feed<Notification>>({ queryKey: notificationKeys.lists })
        .flatMap(([, list]) => list?.pages ?? [])
        .flatMap(({ items }) => items)
        .find(({ id }) => id === notificationId),
    initialDataUpdatedAt: 0,
  });
}
