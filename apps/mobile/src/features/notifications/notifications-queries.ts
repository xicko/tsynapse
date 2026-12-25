import type { Notification } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useLateFailure } from '@/components/use-late-failure';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';
import type { Feed } from '@/queries/feed-pages';
import { withoutItem, type Page } from '@/queries/pages';
import { useFeed } from '@/queries/use-feed';
import { useSingleMutation } from '@/queries/use-single-mutation';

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

export function useDeleteNotification(notificationId: string, everyCopy: readonly string[]) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const reportLateFailure = useLateFailure('Notification not deleted');
  return useSingleMutation({
    mutationKey: notificationKeys.remove(notificationId),
    mutationFn: () =>
      ignoreMissing(
        everyCopy.length > 1
          ? api.POST('/notification-deletions', { body: { notificationIds: [...everyCopy] } })
          : api.DELETE('/notifications/{notificationId}', { params: { path: { notificationId } } }),
      ),
    onSuccess: async () => {
      const lists = { queryKey: notificationKeys.lists };
      await queryClient.cancelQueries(lists);
      for (const id of everyCopy) queryClient.setQueriesData(lists, withoutItem(id));
    },
    onError: reportLateFailure,
    onSettled: () => void queryClient.invalidateQueries({ queryKey: notificationKeys.lists }),
  });
}
