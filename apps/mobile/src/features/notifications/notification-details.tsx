import { t } from '@lingui/core/macro';
import type { Notification } from '@tsynapse/api';
import { Ban, Filter, Workflow } from '@tamagui/lucide-icons';
import { Text } from '@tsynapse/ui';
import { QuietActions } from '@tsynapse/ui/content/quiet-actions';
import { YStack } from 'tamagui';

import { QuietCopy } from '@/components/copy-button';
import { DeleteButton } from '@/components/delete-button';
import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';
import { useOpenedAsRead } from '@/reading/use-opened-as-read';
import { fullTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import type { NotificationApp } from './notification-filter';
import { blockLabelOf, makeRuleOf, textOf } from './notification-menu';
import { appNameOf, conversationOf } from './notification-text';
import { appIdsOf, devicesOf, dismissedAtOf, idsOfMessage } from './same-message';

export function NotificationText({ notification }: { readonly notification: Notification }) {
  const { body, appId, channelName, postedAt } = notification;
  const dismissedAt = dismissedAtOf(notification);
  const appIds = appIdsOf(notification);
  const now = useNow();
  const { nameOf } = useTailnetDevices();
  const conversation = conversationOf(notification);
  useOpenedAsRead({
    keys: idsOfMessage(notification).map((id) => `notification:${id}`),
    at: postedAt,
    withEarlier: true,
  });
  const facts = [
    devicesOf(notification).map(nameOf).filter(Boolean).join(', '),
    appNameOf(notification) === appId && appIds.length === 1 ? undefined : appIds.join(', '),
    channelName ? t`Kind: ${channelName}` : undefined,
    `${fullTime(postedAt, now)} (${timeAgo(postedAt, now)})`,
    dismissedAt ? t`Opened or removed there ${{ time: timeAgo(dismissedAt, now) }}` : undefined,
  ];
  return (
    <>
      <YStack gap="$2">
        {conversation ? <Text fontWeight="600">{conversation}</Text> : null}
        <Text select="text">{body || t`This notification has no text.`}</Text>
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
  readonly onBlock: () => void;
  readonly onDelete: () => void;
};

export function NotificationActions({
  notification,
  onOnly,
  onBlock,
  onDelete,
}: NotificationActionsProps) {
  const { appId } = notification;
  return (
    <YStack gap="$3">
      <QuietActions
        more={t`More for this notification`}
        actions={[
          {
            name: 'only',
            words: t`Only this app`,
            icon: Filter,
            run: () => onOnly({ id: appId, name: appNameOf(notification) }),
          },
          {
            name: 'rule',
            words: t`Make a rule`,
            icon: Workflow,
            opensDialog: true,
            run: () => makeRuleOf(notification),
          },
          { name: 'block', words: blockLabelOf(notification), icon: Ban, run: onBlock },
        ]}
      >
        <QuietCopy
          label={t`Copy text`}
          text={textOf(notification)}
          isSecret={notification.code !== undefined}
        />
      </QuietActions>
      <DeleteButton self="flex-start" onPress={onDelete} />
    </YStack>
  );
}
