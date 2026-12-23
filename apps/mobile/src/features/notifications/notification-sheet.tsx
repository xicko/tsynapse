import type { Notification } from '@tsynapse/api';
import { Ban, Filter, Trash2 } from '@tamagui/lucide-icons';
import { BottomSheet, Button, ErrorState, LoadingState, showToast } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, XStack, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { CopyButton } from '@/features/devices/copy-button';
import { failureMessage } from '@/hub/failure';
import { isMissing } from '@/hub/is-missing';
import { useProblem } from '@/queries/use-problem';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { fullTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import type { NotificationApp } from './notification-filter';
import { appNameOf, conversationOf, headingOf } from './notification-text';
import { useDeleteNotification, useNotification } from './notifications-queries';

const sheetId = 'notification-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'notification-sheet': SheetDefinition<{
      payload: { readonly notificationId: string };
      returnValue: NotificationApp | undefined;
    }>;
  }
}

async function closeDeleted() {
  await SheetManager.hide(sheetId);
  showToast({ title: 'Notification deleted' });
}

async function blockApp(appId: string) {
  await SheetManager.hide(sheetId);
  await SheetManager.show('notification-rule-sheet', { payload: { kind: 'app', pattern: appId } });
}

function NotificationDetails({ notification }: { readonly notification: Notification }) {
  const { id, title, body, appId, postedAt } = notification;
  const now = useNow();
  const { nameOf } = useTailnetDevices();
  const remove = useDeleteNotification(id);
  const appName = appNameOf(notification);
  const conversation = conversationOf(notification);
  const facts = [nameOf(notification.deviceId), appName === appId ? undefined : appId];

  return (
    <>
      <SheetScroll>
        <YStack gap="$2">
          {conversation ? <Text fontWeight="600">{conversation}</Text> : null}
          <Text select="text">{body || 'This notification has no text.'}</Text>
        </YStack>
        <YStack>
          {facts.map((fact) =>
            fact ? (
              <Text key={fact} color="$textMuted">
                {fact}
              </Text>
            ) : null,
          )}
          <Text color="$textMuted">{`${fullTime(postedAt, now)} (${timeAgo(postedAt, now)})`}</Text>
        </YStack>
      </SheetScroll>
      {remove.error ? (
        <Text role="alert" fontSize="$2" color="$dangerText">
          {failureMessage(remove.error)}
        </Text>
      ) : null}
      <XStack gap="$2" flexWrap="wrap">
        <CopyButton label="Copy text" text={[title, body].filter(Boolean).join('\n')} />
        <Button
          icon={Filter}
          onPress={() => void SheetManager.hide(sheetId, { payload: { id: appId, name: appName } })}
        >
          Only this app
        </Button>
        <Button icon={Ban} onPress={() => void blockApp(appId)}>
          Block this app
        </Button>
        <Button
          color="$dangerText"
          icon={Trash2}
          busy={remove.isPending}
          onPress={() => remove.mutate(undefined, { onSuccess: () => void closeDeleted() })}
        >
          Delete
        </Button>
      </XStack>
    </>
  );
}

function OpenedNotification({ notificationId }: { readonly notificationId: string }) {
  const { data, error, refetch } = useNotification(notificationId);
  const problem = useProblem(error);
  const notification = isMissing(error) ? undefined : data;
  return (
    <BottomSheet
      id={sheetId}
      title={notification ? headingOf(notification) : 'Notification'}
      subtitle={notification && appNameOf(notification)}
    >
      {notification ? (
        <NotificationDetails notification={notification} />
      ) : isMissing(error) ? (
        <ErrorState title="This notification is gone" message="It was deleted or it expired." />
      ) : problem ? (
        <ErrorState
          title="Could not load this notification"
          message={problem}
          onRetry={() => void refetch()}
        />
      ) : (
        <LoadingState message="Loading the notification…" />
      )}
    </BottomSheet>
  );
}

export function NotificationSheet({ payload }: SheetProps<'notification-sheet'>) {
  return payload ? <OpenedNotification notificationId={payload.notificationId} /> : null;
}
