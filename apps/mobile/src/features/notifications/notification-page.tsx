import type { Notification } from '@tsynapse/api';
import { H4, ScrollView, Text, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';

import { AnswerArea } from './answer-area';
import { AppIcon } from './app-icon';
import { NotificationActions, NotificationText } from './notification-details';
import type { NotificationApp } from './notification-filter';
import { blockApp } from './notification-menu';
import { appNameOf, headingOf } from './notification-text';
import { NotificationView } from './notification-view';
import { useNotification } from './notifications-queries';

function goOnAfterwards() {
  const leave = leaveShown();
  return () => {
    leave();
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
  readonly onDelete: (ids: readonly string[]) => void;
};

export function NotificationPage({ notificationId, onOnly, onDelete }: NotificationPageProps) {
  return (
    <NotificationView query={useNotification(notificationId)} fits="page">
      {(notification) => (
        <ScrollView>
          <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$4">
            <Heading notification={notification} />
            <NotificationText notification={notification} />
            <AnswerArea notification={notification} />
            <NotificationActions
              notification={notification}
              onOnly={onOnly}
              onBlock={(appId) => void blockApp(appId)}
              onDelete={() => onDelete(idsOfMessage(notification))}
            />
          </PageColumn>
        </ScrollView>
      )}
    </NotificationView>
  );
}
