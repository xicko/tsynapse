import type { Notification } from '@tsynapse/api';
import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import { Button, GroupPart, RowButton, SwipeAway, type ButtonProps } from '@tsynapse/ui';
import { memo } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import { useCopy } from '@/features/devices/copy-button';
import { timeInDay } from '@/time/format-time';

import { AppIcon, appIconSize } from './app-icon';
import type { EntryRow } from './notification-days';
import type { NotificationApp } from './notification-filter';
import { notificationMenu, textOf } from './notification-menu';
import { appNameOf, conversationOf, headingOf } from './notification-text';
import { oneTimeCodeOf, spacedCode } from './one-time-code';

const touchBeyond = { top: 4, bottom: 4 } as const;

function SmallButton(props: ButtonProps) {
  return <Button height={36} px="$3" fontSize="$2" hitSlop={touchBeyond} {...props} />;
}

function CopyCode({ code }: { readonly code: string }) {
  const { caption, icon, copy } = useCopy(`Copy ${spacedCode(code)}`, code);
  return (
    <SmallButton icon={icon} onPress={copy}>
      {caption}
    </SmallButton>
  );
}

type NotificationRowProps = {
  readonly row: EntryRow;
  readonly deviceName: string | undefined;
  readonly now: number;
  readonly shown?: boolean | undefined;
  readonly onOpen: (notification: Notification) => void;
  readonly onOnly: (app: NotificationApp) => void;
  readonly onUnfold: (notificationId: string) => void;
  readonly onFold: (notificationIds: readonly string[]) => void;
  readonly onAway: (notificationIds: readonly string[]) => void;
};

export const NotificationRow = memo(function NotificationRow({
  row: { notification, folded, unfolded, first, last },
  deviceName,
  now,
  shown,
  onOpen,
  onOnly,
  onUnfold,
  onFold,
  onAway,
}: NotificationRowProps) {
  const { id, body, iconUrl, postedAt, dismissedAt } = notification;
  const conversation = conversationOf(notification);
  const appName = appNameOf(notification);
  const code = oneTimeCodeOf(textOf(notification));
  const canFold = unfolded.length > 0;
  const open = () => onOpen(notification);
  const putAway = () => onAway([id, ...folded]);
  const menu = notificationMenu({
    notification,
    alike: folded.length,
    onOpen: open,
    onOnly,
    onAway: putAway,
  });
  return (
    <GroupPart first={first} last={last}>
      <SwipeAway
        label={folded.length > 0 ? `Delete ${folded.length + 1}` : 'Delete'}
        onAway={putAway}
      >
        <View bg={shown ? '$accentSurface' : '$surface'}>
          <RowButton title={headingOf(notification)} shown={shown} actions={menu} onPress={open}>
            <AppIcon name={appName} url={iconUrl} />
            <YStack flex={1} minW={0} gap="$0.5">
              <XStack gap="$2" items="center">
                <Text
                  flex={1}
                  minW={0}
                  fontSize="$3"
                  fontWeight={dismissedAt ? '400' : '600'}
                  color={dismissedAt ? '$textMuted' : '$color'}
                  text="left"
                  numberOfLines={1}
                >
                  {headingOf(notification)}
                </Text>
                <Text shrink={0} fontSize="$2" color="$textMuted">
                  {timeInDay(postedAt, now)}
                </Text>
              </XStack>
              {conversation ? (
                <Text fontSize="$2" fontWeight="500" text="left" numberOfLines={1}>
                  {conversation}
                </Text>
              ) : null}
              {body ? (
                <Text fontSize="$3" text="left" numberOfLines={2}>
                  {body}
                </Text>
              ) : null}
              <Text fontSize="$2" color="$textMuted" text="left" numberOfLines={1}>
                {[appName, deviceName].filter(Boolean).join(' · ')}
              </Text>
            </YStack>
          </RowButton>
          {code || folded.length > 0 || canFold ? (
            <XStack pl={appIconSize + 28} pr="$4" py="$1" pb="$2" gap="$2" flexWrap="wrap">
              {code ? <CopyCode code={code} /> : null}
              {folded.length > 0 ? (
                <SmallButton icon={ChevronDown} onPress={() => onUnfold(id)}>
                  {`${folded.length} more`}
                </SmallButton>
              ) : null}
              {canFold ? (
                <SmallButton icon={ChevronUp} onPress={() => onFold(unfolded)}>
                  Show less
                </SmallButton>
              ) : null}
            </XStack>
          ) : null}
        </View>
      </SwipeAway>
    </GroupPart>
  );
});
