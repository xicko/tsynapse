import type { Notification } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { H4, ScrollView, Text, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';
import { rememberNeighbor } from '@/navigation/details/arrows-in-list';
import { showItem } from '@/navigation/details/shown-item';

import { AppIcon } from './app-icon';
import { NotificationActions, NotificationText } from './notification-details';
import type { NotificationApp } from './notification-filter';
import { blockApp } from './notification-menu';
import { appNameOf, headingOf } from './notification-text';
import { NotificationView } from './notification-view';
import { useOneNotification } from './notifications-queries';

function goOnAfterwards() {
  const showNext = rememberNeighbor();
  return () => {
    if (!showNext()) showItem(undefined);
    showToast({ title: 'Notification deleted' });
  };
}

function Heading({ notification }: { readonly notification: Notification }) {
  const appName = appNameOf(notification);
  return (
    <XStack items="center" gap="$3">
      <AppIcon name={appName} url={notification.iconUrl} />
      <YStack flex={1} minW={0}>
        <H4 numberOfLines={3}>{headingOf(notification)}</H4>
        <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
          {appName}
        </Text>
      </YStack>
    </XStack>
  );
}

type NotificationPageProps = {
  readonly notificationId: string;
  readonly onOnly: (app: NotificationApp) => void;
};

export function NotificationPage({ notificationId, onOnly }: NotificationPageProps) {
  return (
    <NotificationView query={useOneNotification(notificationId)}>
      {(notification) => (
        <ScrollView>
          <PageColumn kind="text" py={pageEdge} gap="$4">
            <Heading notification={notification} />
            <NotificationText notification={notification} />
            <NotificationActions
              notification={notification}
              onOnly={onOnly}
              onBlock={(appId) => void blockApp(appId)}
              onDelete={goOnAfterwards}
            />
          </PageColumn>
        </ScrollView>
      )}
    </NotificationView>
  );
}
