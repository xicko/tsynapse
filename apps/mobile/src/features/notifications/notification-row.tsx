import { Button } from '@tsynapse/ui';
import type { Notification } from '@tsynapse/api';
import { memo } from 'react';
import { Text, YStack } from 'tamagui';

import { exactTime, timeAgo } from '@/time/format-time';

import { AppIcon } from './app-icon';
import { appNameOf, conversationOf, headingOf } from './notification-text';

type NotificationRowProps = {
  readonly notification: Notification;
  readonly deviceName: string | undefined;
  readonly now: number;
  readonly first: boolean;
  readonly last: boolean;
  readonly onOpen: (notification: Notification) => void;
};

export const NotificationRow = memo(function NotificationRow({
  notification,
  deviceName,
  now,
  first,
  last,
  onOpen,
}: NotificationRowProps) {
  const { body, iconUrl, postedAt } = notification;
  const conversation = conversationOf(notification);
  const appName = appNameOf(notification);
  return (
    <Button
      height="auto"
      bg="$surface"
      py="$3"
      items="flex-start"
      gap="$1"
      borderTopLeftRadius={first ? 16 : 0}
      borderTopRightRadius={first ? 16 : 0}
      borderBottomLeftRadius={last ? 16 : 0}
      borderBottomRightRadius={last ? 16 : 0}
      icon={<AppIcon name={appName} url={iconUrl} />}
      onPress={() => onOpen(notification)}
    >
      <YStack flex={1} minW={0}>
        <Text fontSize="$4" fontWeight="600" text="left" numberOfLines={2}>
          {headingOf(notification)}
        </Text>
        {conversation ? (
          <Text text="left" numberOfLines={1}>
            {conversation}
          </Text>
        ) : null}
        {body ? (
          <Text fontSize="$4" fontWeight="500" text="left" numberOfLines={4}>
            {body}
          </Text>
        ) : null}
        {deviceName ? (
          <Text color="$textMuted" text="left" numberOfLines={1}>
            {deviceName}
          </Text>
        ) : null}
        <Text color="$textMuted" text="left" numberOfLines={1}>
          {appName}
        </Text>
        <Text color="$textMuted" text="left">
          {`${exactTime(postedAt, now)} (${timeAgo(postedAt, now)})`}
        </Text>
      </YStack>
    </Button>
  );
});
