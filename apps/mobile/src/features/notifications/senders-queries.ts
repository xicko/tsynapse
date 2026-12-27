import { t } from '@lingui/core/macro';
import { ApiError, type NotificationSender, type NotificationSenderList } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';

import { notificationKeys } from './keys';

const nobody: readonly NotificationSender[] = [];

export function useNotificationSenders(): readonly NotificationSender[] {
  const { api } = useHub();
  const query = useQuery({
    queryKey: notificationKeys.senders,
    queryFn: async ({ signal }): Promise<NotificationSenderList> => {
      try {
        return await unwrap(api.GET('/notification-senders', { signal }));
      } catch (error) {
        if (error instanceof ApiError && error.status === 404) return { items: [] };
        throw error;
      }
    },
  });
  useTellMissing(query, t`notification access`);
  return query.data?.items ?? nobody;
}
