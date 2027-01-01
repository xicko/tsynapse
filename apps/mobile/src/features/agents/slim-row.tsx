import { Pin } from '@tamagui/lucide-icons';
import { t } from '@lingui/core/macro';
import {
  Badge,
  Button,
  describedBy,
  menuTrigger,
  type MenuItem,
  Text,
  wordsFromTheStart,
} from '@tsynapse/ui';
import { useId, type ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { useHasSidebar } from '@/navigation/layout-store';

import { isSaidInLists, type ShownState, StateLine } from './session-state';

const givesWayFirst = 100;

type SlimRowProps = {
  readonly name: string;
  readonly label: string;
  readonly description?: string;
  readonly state?: ShownState;
  readonly saysState?: boolean;
  readonly text: string;
  readonly when: string;
  readonly news?: boolean;
  readonly pinned?: boolean;
  readonly archived?: boolean | undefined;
  readonly progress?: string | undefined;
  readonly shown?: boolean | undefined;
  readonly menu?: readonly MenuItem[];
  readonly end?: ReactNode;
  readonly below?: ReactNode;
  readonly onPress: (event: unknown) => void;
};

function StateDot({ color }: Pick<ShownState, 'color'>) {
  return (
    <View
      shrink={0}
      width="$2"
      height="$2"
      rounded="$round"
      borderWidth="$line.fine"
      borderColor={color}
      bg={color === '$textMuted' ? 'transparent' : color}
    />
  );
}

export function SlimRow({
  name,
  label,
  description,
  state,
  saysState = state !== undefined && isSaidInLists(state),
  text,
  when,
  news = false,
  pinned = false,
  archived = false,
  progress,
  shown,
  menu,
  end,
  below,
  onPress,
}: SlimRowProps) {
  const id = useId();
  const isDense = useHasSidebar();
  return (
    <XStack items="center" rounded="$4" bg={shown ? '$control' : 'transparent'}>
      <Button
        look="ghost"
        aria-label={label}
        {...(description ? describedBy([`${id}text`, `${id}when`].join(' '), description) : {})}
        {...(shown === undefined ? {} : { 'aria-current': shown })}
        {...(menu ? menuTrigger(name, menu) : {})}
        flex={1}
        minW={0}
        height="auto"
        minH={isDense ? '$row' : '$9'}
        px="$2"
        py="$2"
        justify="flex-start"
        onPress={onPress}
      >
        <YStack flex={1} minW={0} gap="$0.5" {...wordsFromTheStart}>
          <XStack items="center" gap="$2">
            <StateDot color={state?.color ?? '$textMuted'} />
            <Text
              flex={1}
              minW={0}
              fontSize={isDense ? '$2' : '$4'}
              fontWeight={news ? '600' : '500'}
              numberOfLines={1}
            >
              {name}
            </Text>
            {archived ? <Badge>{t`Archived`}</Badge> : null}
            {pinned ? <Pin size="$icon.small" color="$textMuted" /> : null}
            {news ? <View width="$2" height="$2" rounded="$round" bg="$accentText" /> : null}
            <Text
              id={`${id}when`}
              shrink={0}
              fontSize="$1"
              color="$textFaint"
              fontVariant={['tabular-nums']}
            >
              {when}
            </Text>
          </XStack>
          <XStack items="center" gap="$2" pl="$4">
            {state && saysState ? (
              <View shrink={1}>
                <StateLine plain inHeader {...state} />
              </View>
            ) : null}
            <Text
              id={`${id}text`}
              grow={1}
              shrink={givesWayFirst}
              flexBasis={0}
              minW={0}
              fontSize={isDense ? '$1' : '$2'}
              lineHeight="$2"
              color="$textFaint"
              numberOfLines={1}
            >
              {[progress, text].filter(Boolean).join(' · ')}
            </Text>
          </XStack>
          {below ? <View pl="$4">{below}</View> : null}
        </YStack>
      </Button>
      {end}
    </XStack>
  );
}
