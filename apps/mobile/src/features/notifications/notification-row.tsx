import { plural, t } from '@lingui/core/macro';
import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import {
  ChosenMark,
  GroupPart,
  type MenuItem,
  oneLineOrTwo,
  QuietButton,
  RowButton,
  scale,
  SwipeAway,
  Text,
} from '@tsynapse/ui';
import { memo } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { CopyButton } from '@/components/copy-button';
import { timeInDay } from '@/time/format-time';
import { useClock } from '@/time/use-now';

import { AppIcon, appIconSize } from './app-icon';
import type { EntryRow } from './notification-days';
import type { NotificationApp } from './notification-filter';
import { notificationMenu } from './notification-menu';
import { appNameOf, conversationOf, headingOf } from './notification-text';
import { spacedCode } from './one-time-code';
import { dismissedAtOf } from './same-message';
import { idsOf } from './use-notification-rows';

const besideIcon = scale.space[4] + appIconSize + scale.space[3];

type NotificationRowProps = {
  readonly row: EntryRow;
  readonly deviceName: string | undefined;
  readonly shown: boolean | undefined;
  readonly chosen: boolean | undefined;
  readonly selectionActions: readonly MenuItem[];
  readonly takesPress: (event: unknown, ids: readonly string[]) => boolean;
  readonly onChoose: (ids: readonly string[]) => void;
  readonly onOpen: (notificationId: string) => void;
  readonly onOnly: (app: NotificationApp) => void;
  readonly onUnfold: (notificationId: string) => void;
  readonly onFold: (notificationIds: readonly string[]) => void;
  readonly onAway: (notificationIds: readonly string[]) => void;
};

export const NotificationRow = memo(function NotificationRow({
  row,
  deviceName,
  shown,
  chosen,
  selectionActions,
  takesPress,
  onChoose,
  onOpen,
  onOnly,
  onUnfold,
  onFold,
  onAway,
}: NotificationRowProps) {
  const { notification, folded, unfolded, first, last } = row;
  const { id, body, code, iconUrl, postedAt } = notification;
  const dismissedAt = dismissedAtOf(notification);
  const conversation = conversationOf(notification);
  const appName = appNameOf(notification);
  const canFold = unfolded.length > 0;
  const ids = idsOf(row);
  const time = useClock((now) => timeInDay(postedAt, now));
  const open = () => onOpen(id);
  const putAway = () => onAway(ids);
  const menu = notificationMenu({
    notification,
    alike: folded.length,
    onOpen: open,
    onChoose: () => onChoose(ids),
    onOnly,
    onAway: putAway,
  });
  return (
    <GroupPart first={first} last={last}>
      <SwipeAway
        label={folded.length > 0 ? t`Delete ${{ count: folded.length + 1 }}` : t`Delete`}
        onAway={putAway}
      >
        <View bg={shown || chosen ? '$control' : '$surface'}>
          <RowButton
            title={headingOf(notification)}
            shown={shown}
            chosen={chosen}
            actions={chosen === undefined ? menu : selectionActions}
            onPress={(event) => {
              if (!takesPress(event, ids)) open();
            }}
          >
            {chosen ? <ChosenMark size={appIconSize} /> : <AppIcon name={appName} url={iconUrl} />}
            <YStack flex={1} minW={0}>
              <XStack gap="$2" items="center">
                <Text
                  flex={1}
                  minW={0}
                  fontSize="$3"
                  fontWeight={dismissedAt ? '400' : '600'}
                  color={dismissedAt ? '$textMuted' : '$color'}
                  text="left"
                  numberOfLines={oneLineOrTwo()}
                >
                  {headingOf(notification)}
                </Text>
                <Text shrink={0} fontSize="$2" color="$textMuted">
                  {time}
                </Text>
              </XStack>
              {conversation ? (
                <Text fontSize="$2" fontWeight="500" text="left" numberOfLines={oneLineOrTwo()}>
                  {conversation}
                </Text>
              ) : null}
              {body ? (
                <Text fontSize="$3" text="left" numberOfLines={2}>
                  {body}
                </Text>
              ) : null}
              <Text fontSize="$2" color="$textMuted" text="left" numberOfLines={oneLineOrTwo()}>
                {[appName, deviceName].filter(Boolean).join(' · ')}
              </Text>
            </YStack>
          </RowButton>
          {code || folded.length > 0 || canFold ? (
            <XStack
              pl={code ? besideIcon : besideIcon - scale.space[2]}
              pr="$4"
              pt={code ? '$1' : 0}
              pb="$2"
              columnGap="$1"
              rowGap="$2"
              flexWrap="wrap"
            >
              {code ? (
                <CopyButton
                  label={t`Copy ${{ code: spacedCode(code) }}`}
                  text={code}
                  isSecret
                  look={shown || chosen ? 'outline' : 'secondary'}
                />
              ) : null}
              {folded.length > 0 ? (
                <QuietButton icon={ChevronDown} onPress={() => onUnfold(id)}>
                  {plural({ count: folded.length }, { one: '# more', other: '# more' })}
                </QuietButton>
              ) : null}
              {canFold ? (
                <QuietButton icon={ChevronUp} onPress={() => onFold(unfolded)}>
                  {t`Show less`}
                </QuietButton>
              ) : null}
            </XStack>
          ) : null}
        </View>
      </SwipeAway>
    </GroupPart>
  );
});
