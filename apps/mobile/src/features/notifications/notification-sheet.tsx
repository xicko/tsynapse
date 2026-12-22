import type { Notification } from '@tsynapse/api';
import { Ban, Filter, Trash2 } from '@tamagui/lucide-icons';
import { BottomSheet, showToast } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Button, Spinner, Text, XStack, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { CopyButton } from '@/features/devices/copy-button';
import { useNow } from '@/features/devices/use-now';
import { failureMessage } from '@/hub/failure';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { exactTime, timeAgo } from '@/time/format-time';

import type { NotificationApp } from './notification-filter';
import { appNameOf, conversationOf, headingOf } from './notification-text';
import { useDeleteNotification } from './notifications-queries';

const sheetId = 'notification-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'notification-sheet': SheetDefinition<{
      payload: { readonly notification: Notification };
      returnValue: NotificationApp | undefined;
    }>;
  }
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

  const removeAndClose = () =>
    remove.mutate(undefined, {
      onSuccess: () => {
        void SheetManager.hide(sheetId);
        showToast({ title: 'Notification deleted' });
      },
    });

  return (
    <BottomSheet id={sheetId} title={headingOf(notification)} subtitle={appName}>
      <SheetScroll>
        <YStack gap="$2">
          {conversation ? <Text fontWeight="600">{conversation}</Text> : null}
          <Text select="text">{body || 'This notification has no text.'}</Text>
        </YStack>
        <YStack>
          {facts.map((fact) =>
            fact ? (
              <Text key={fact} color="$color9">
                {fact}
              </Text>
            ) : null,
          )}
          <Text color="$color9">{`${exactTime(postedAt, now)} (${timeAgo(postedAt, now)})`}</Text>
        </YStack>
      </SheetScroll>
      {remove.error ? (
        <Text role="alert" fontSize="$2" color="$red9">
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
          color="$red9"
          icon={remove.isPending ? <Spinner size="small" color="$red9" /> : Trash2}
          disabled={remove.isPending}
          aria-disabled={remove.isPending}
          aria-busy={remove.isPending}
          onPress={removeAndClose}
        >
          Delete
        </Button>
      </XStack>
    </BottomSheet>
  );
}

export function NotificationSheet({ payload }: SheetProps<'notification-sheet'>) {
  return payload ? <NotificationDetails notification={payload.notification} /> : null;
}
