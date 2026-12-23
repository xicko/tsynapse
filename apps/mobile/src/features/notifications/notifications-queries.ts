import type { Notification } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';

import { useLateFailure } from '@/components/use-late-failure';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { unwrap } from '@/hub/unwrap';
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

export function useDeleteNotification(notificationId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const reportLateFailure = useLateFailure('Notification not deleted');
  return useSingleMutation({
    mutationKey: notificationKeys.remove(notificationId),
    mutationFn: () =>
      ignoreMissing(
        api.DELETE('/notifications/{notificationId}', { params: { path: { notificationId } } }),
      ),
    onSuccess: async () => {
      const lists = { queryKey: notificationKeys.lists };
      await queryClient.cancelQueries(lists);
      queryClient.setQueriesData(lists, withoutItem(notificationId));
    },
    onError: reportLateFailure,
    onSettled: () => void queryClient.invalidateQueries({ queryKey: notificationKeys.lists }),
  });
}
