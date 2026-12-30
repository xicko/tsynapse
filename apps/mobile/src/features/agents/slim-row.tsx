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

const givesWayFirst = 100;

type SlimRowProps = {
  readonly name: string;
  readonly label: string;
  readonly description?: string;
  readonly mark: ReactNode;
  readonly state?: ReactNode;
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

export function SlimRow({
  name,
  label,
  description,
  mark,
  state,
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
        <XStack flex={1} minW={0} items="center" gap="$2.5" {...wordsFromTheStart}>
          {mark}
          <YStack flex={1} minW={0} gap="$0.5">
            <XStack items="center" gap="$2">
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
              <Text
                id={`${id}when`}
                shrink={0}
                fontSize="$1"
                color="$textFaint"
                fontVariant={['tabular-nums']}
              >
                {when}
              </Text>
              {news ? <View width="$2" height="$2" rounded="$round" bg="$accentText" /> : null}
            </XStack>
            <XStack items="center" gap="$2">
              {state ? <View shrink={1}>{state}</View> : null}
              <Text
                id={`${id}text`}
                grow={1}
                shrink={givesWayFirst}
                flexBasis={0}
                minW={0}
                fontSize={isDense ? '$1' : '$2'}
                color="$textFaint"
                numberOfLines={1}
              >
                {[progress, text].filter(Boolean).join(' · ')}
              </Text>
            </XStack>
            {below}
          </YStack>
        </XStack>
      </Button>
      {end}
    </XStack>
  );
}
