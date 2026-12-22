import type { Notification } from '@tsynapse/api';

import { FeedList } from '@/queries/feed-list';

import type { FilterQuery } from './notification-filter';
import { NotificationRow } from './notification-row';
import { useNotifications } from './notifications-queries';

const nothingYet = {
  title: 'No notifications yet',
  message: 'Phones that mirror their notifications to this hub show them here.',
};
const nothingFound = {
  title: 'Nothing matches',
  message: 'Change or clear the filters to see more notifications.',
};

type NotificationListProps = {
  readonly query: FilterQuery;
  readonly now: number;
  readonly deviceName: (deviceId: string) => string | undefined;
  readonly onOpen: (notification: Notification) => void;
};

export function NotificationList({ query, now, deviceName, onOpen }: NotificationListProps) {
  const filtered = Object.keys(query).length > 0;
  return (
    <FeedList
      feed={useNotifications(query)}
      loading="Loading notifications…"
      failed="Could not load notifications"
      empty={filtered ? nothingFound : nothingYet}
      countNew={(waiting) => `${waiting} new notification${waiting === 1 ? '' : 's'}`}
      gap={2}
      renderItem={(notification, { first, last }) => (
        <NotificationRow
          notification={notification}
          deviceName={deviceName(notification.deviceId)}
          now={now}
          first={first}
          last={last}
          onOpen={onOpen}
        />
      )}
    />
  );
}
