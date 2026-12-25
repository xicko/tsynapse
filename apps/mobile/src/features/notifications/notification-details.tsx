import type { Notification } from '@tsynapse/api';
import { Ban, Filter, Trash2 } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { CopyButton } from '@/features/devices/copy-button';
import { failureMessage } from '@/hub/failure';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { fullTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import type { NotificationApp } from './notification-filter';
import { textOf } from './notification-menu';
import { appNameOf, conversationOf } from './notification-text';
import { useDeleteNotification } from './notifications-queries';
import { appIdsOf, devicesOf, dismissedAtOf, idsOfMessage } from './same-message';

export function NotificationText({ notification }: { readonly notification: Notification }) {
  const { body, appId, postedAt } = notification;
  const dismissedAt = dismissedAtOf(notification);
  const appIds = appIdsOf(notification);
  const now = useNow();
  const { nameOf } = useTailnetDevices();
  const conversation = conversationOf(notification);
  const facts = [
    devicesOf(notification).map(nameOf).filter(Boolean).join(', '),
    appNameOf(notification) === appId && appIds.length === 1 ? undefined : appIds.join(', '),
    `${fullTime(postedAt, now)} (${timeAgo(postedAt, now)})`,
    dismissedAt ? `Opened or removed there ${timeAgo(dismissedAt, now)}` : undefined,
  ];
  return (
    <>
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
      </YStack>
    </>
  );
}

type NotificationActionsProps = {
  readonly notification: Notification;
  readonly onOnly: (app: NotificationApp) => void;
  readonly onBlock: (appId: string) => void;
  readonly onDelete: () => () => void;
};

export function NotificationActions({
  notification,
  onOnly,
  onBlock,
  onDelete,
}: NotificationActionsProps) {
  const { id, appId } = notification;
  const remove = useDeleteNotification(id, idsOfMessage(notification));
  return (
    <>
      {remove.error ? (
        <Text role="alert" fontSize="$2" color="$dangerText">
          {failureMessage(remove.error)}
        </Text>
      ) : null}
      <XStack gap="$2" flexWrap="wrap">
        <CopyButton label="Copy text" text={textOf(notification)} />
        <Button icon={Filter} onPress={() => onOnly({ id: appId, name: appNameOf(notification) })}>
          Only this app
        </Button>
        <Button icon={Ban} onPress={() => onBlock(appId)}>
          Block this app
        </Button>
        <Button
          color="$dangerText"
          icon={Trash2}
          busy={remove.isPending}
          onPress={() => remove.mutate(undefined, { onSuccess: onDelete() })}
        >
          Delete
        </Button>
      </XStack>
    </>
  );
}
