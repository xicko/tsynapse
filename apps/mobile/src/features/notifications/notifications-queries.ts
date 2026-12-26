import type { Notification } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';
import type { Feed } from '@/queries/feed-pages';
import type { Page } from '@/queries/pages';
import { useFeed } from '@/queries/use-feed';

import { notificationKeys } from './keys';
import type { FilterQuery } from './notification-filter';

const pageSize = 50;

export function useNotifications(filter: FilterQuery) {
  const { api } = useHub();
  return useFeed<Notification>({
    queryKey: notificationKeys.list(filter),
    itemsComeLate: true,
    fetchPage: (cursor, signal): Promise<Page<Notification>> =>
      unwrap(
        api.GET('/notifications', {
          params: { query: { ...filter, limit: pageSize, cursor } },
          signal,
        }),
      ),
  });
}

function useNotification(notificationId: string) {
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

export function useOneNotification(notificationId: string) {
  const { data, error, refetch } = useNotification(notificationId);
  const gone = isMissing(error);
  return { notification: gone ? undefined : data, gone, error, refetch };
}

export type OneNotification = ReturnType<typeof useOneNotification>;
