import { Pin } from '@tamagui/lucide-icons';
import { t } from '@lingui/core/macro';
import { Badge, Button, menuTrigger, type MenuItem, Text, wordsFromTheStart } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

const givesWayFirst = 100;

type SlimRowProps = {
  readonly name: string;
  readonly label: string;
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
  return (
    <XStack items="center" rounded="$4" bg={shown ? '$accentSurface' : 'transparent'}>
      <Button
        look="ghost"
        aria-label={label}
        {...(shown === undefined ? {} : { 'aria-current': shown })}
        {...(menu ? menuTrigger(name, menu) : {})}
        flex={1}
        minW={0}
        height="auto"
        minH="$bar"
        px="$2"
        py="$2"
        justify="flex-start"
        onPress={onPress}
      >
        <XStack flex={1} minW={0} items="center" gap="$2.5" {...wordsFromTheStart}>
          {mark}
          <YStack flex={1} minW={0} gap="$0.5">
            <XStack items="center" gap="$2">
              <Text flex={1} minW={0} fontSize="$3" fontWeight="600" numberOfLines={1}>
                {name}
              </Text>
              {archived ? <Badge>{t`Archived`}</Badge> : null}
              {news ? <Badge tone="accent">{t`New`}</Badge> : null}
              {pinned ? <Pin size="$icon.small" color="$textMuted" /> : null}
              <Text shrink={0} fontSize="$1" color="$textMuted" fontVariant={['tabular-nums']}>
                {[progress, when].filter(Boolean).join(' · ')}
              </Text>
            </XStack>
            <XStack items="center" gap="$2">
              {state ? <View shrink={1}>{state}</View> : null}
              <Text
                grow={1}
                shrink={givesWayFirst}
                flexBasis={0}
                minW={0}
                fontSize="$2"
                color="$textMuted"
                numberOfLines={1}
              >
                {text}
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
