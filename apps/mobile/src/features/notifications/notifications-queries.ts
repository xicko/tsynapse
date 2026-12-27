import type { Notification } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import type { Feed } from '@/queries/feed-pages';
import type { Page } from '@/queries/pages';
import { feedOptions, useFeed } from '@/queries/use-feed';

import { notificationKeys } from './keys';
import type { FilterQuery } from './notification-filter';

const pageSize = 50;

export function useNotifications(filter: FilterQuery) {
  const { api } = useHub();
  return useFeed(
    feedOptions({
      queryKey: notificationKeys.list(filter),
      itemsComeLate: true,
      fetchPage: (cursor, signal): Promise<Page<Notification>> =>
        unwrap(
          api.GET('/notifications', {
            params: { query: { ...filter, limit: pageSize, cursor } },
            signal,
          }),
        ),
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
