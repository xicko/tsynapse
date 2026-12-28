import { plural, t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import type { MenuItem } from '@tsynapse/ui';

import { FeedList } from '@/queries/feed-list';
import type { Selection } from '@/selection/use-selection';

import { FirstPhone } from './first-phone';
import type { NotificationApp } from './notification-filter';
import { NotificationRow } from './notification-row';
import { NotificationsShape } from './notifications-shape';
import { devicesOf } from './same-message';
import { idsOf, type NotificationRows } from './use-notification-rows';

const nothingYet = {
  title: t`No notifications yet`,
  message: t`Phones that mirror their notifications to this hub show them here.`,
  step: <FirstPhone />,
};
const nothingFound = {
  title: t`Nothing matches`,
  message: t`Change or clear the filters to see more notifications.`,
  isPlain: true,
};

function countNew(waiting: number, late: number): string {
  if (late === 0) {
    return plural(waiting, { one: '# new notification', other: '# new notifications' });
  }
  if (late === waiting) {
    return plural(late, {
      one: '# older notification arrived',
      other: '# older notifications arrived',
    });
  }
  return plural(waiting, {
    one: `# new notification, ${late} of them older`,
    other: `# new notifications, ${late} of them older`,
  });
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
  readonly list: NotificationRows;
  readonly filtered: boolean;
  readonly selection: Selection;
  readonly selectionActions: readonly MenuItem[];
  readonly deviceName: (deviceId: string) => string | undefined;
  readonly isShown: (notificationId: string) => boolean | undefined;
  readonly onOpen: (notificationId: string) => void;
  readonly onOnly: (app: NotificationApp) => void;
  readonly onAway: (notificationIds: readonly string[]) => void;
};

export function NotificationList({
  list: { feed, rows, unfold, fold },
  filtered,
  selection,
  selectionActions,
  deviceName,
  isShown,
  onOpen,
  onOnly,
  onAway,
}: NotificationListProps) {
  return (
    <FeedList
      feed={feed}
      loading={t`Loading notifications…`}
      shape={<NotificationsShape />}
      failed={t`Could not load notifications`}
      empty={filtered ? nothingFound : nothingYet}
      countNew={countNew}
      gap={0}
      column="list"
      rowsOf={() => rows}
      keyOf={({ key }) => key}
      isHeading={(row) => 'day' in row}
      renderRow={(row) =>
        'day' in row ? (
          <DayHeading>{row.day}</DayHeading>
        ) : (
          <NotificationRow
            row={row}
            deviceName={devicesOf(row.notification).map(deviceName).filter(Boolean).join(', ')}
            shown={selection.choosing ? undefined : isShown(row.notification.id)}
            chosen={selection.isChosen(idsOf(row))}
            selectionActions={selectionActions}
            takesPress={selection.takesPress}
            onChoose={selection.choose}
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
