import type { Notification } from '@tsynapse/api';
import { useState } from 'react';
import { Text } from 'tamagui';

import { FeedList } from '@/queries/feed-list';

import { notificationRows } from './notification-days';
import type { FilterQuery, NotificationApp } from './notification-filter';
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
const nothingOpened: ReadonlySet<string> = new Set();

function countNew(waiting: number, late: number): string {
  const notifications = waiting === 1 ? 'notification' : 'notifications';
  if (late === 0) return `${waiting} new ${notifications}`;
  if (late === waiting) return `${late} older ${notifications} arrived`;
  return `${waiting} new ${notifications}, ${late} of them older`;
}

function DayHeading({ children }: { readonly children: string }) {
  return (
    <Text
      role="heading"
      bg="$background"
      px="$1"
      py="$2"
      fontSize="$2"
      fontWeight="600"
      color="$textMuted"
    >
      {children}
    </Text>
  );
}

type NotificationListProps = {
  readonly query: FilterQuery;
  readonly now: number;
  readonly deviceName: (deviceId: string) => string | undefined;
  readonly away: ReadonlySet<string>;
  readonly isShown: (notificationId: string) => boolean | undefined;
  readonly onOpen: (notification: Notification) => void;
  readonly onOnly: (app: NotificationApp) => void;
  readonly onAway: (notificationIds: readonly string[]) => void;
};

export function NotificationList({
  query,
  now,
  deviceName,
  away,
  isShown,
  onOpen,
  onOnly,
  onAway,
}: NotificationListProps) {
  const [opened, setOpened] = useState(nothingOpened);
  const filtered = Object.keys(query).length > 0;
  const ofOneDevice = query.deviceId?.length === 1;
  const unfold = (id: string) => setOpened((before) => new Set([...before, id]));
  const fold = (ids: readonly string[]) =>
    setOpened((before) => new Set([...before].filter((id) => !ids.includes(id))));

  return (
    <FeedList
      feed={useNotifications(query)}
      loading="Loading notifications…"
      failed="Could not load notifications"
      empty={filtered ? nothingFound : nothingYet}
      countNew={countNew}
      gap={0}
      column="list"
      rowsOf={(notifications) =>
        notificationRows(
          notifications.filter(({ id }) => !away.has(id)),
          opened,
          now,
        )
      }
      keyOf={({ key }) => key}
      isHeading={(row) => 'day' in row}
      renderRow={(row) =>
        'day' in row ? (
          <DayHeading>{row.day}</DayHeading>
        ) : (
          <NotificationRow
            row={row}
            deviceName={ofOneDevice ? undefined : deviceName(row.notification.deviceId)}
            now={now}
            shown={isShown(row.notification.id)}
            onOpen={onOpen}
            onOnly={onOnly}
            onUnfold={unfold}
            onFold={fold}
            onAway={onAway}
          />
        )
      }
    />
  );
}
