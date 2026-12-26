import { ArrowUpDown, ChevronRight, Inbox, Pause, TriangleAlert } from '@tamagui/lucide-icons';
import { Text, XStack } from 'tamagui';

import { reachable } from '@/components/reachable';

import type { News } from './transfers/transfer-news';

const icons = {
  problem: TriangleAlert,
  moving: ArrowUpDown,
  paused: Pause,
  arrived: Inbox,
} as const;

type NewsLineProps = { readonly news: News; readonly onPress: () => void };

export function NewsLine({ news: { kind, text }, onPress }: NewsLineProps) {
  const Icon = icons[kind];
  const color = kind === 'problem' ? '$dangerText' : '$accentText';
  return (
    <XStack
      {...reachable}
      role="button"
      aria-label={`${text}. Show them`}
      items="center"
      gap="$2.5"
      height={44}
      px="$3"
      rounded="$4"
      borderWidth={1}
      borderColor="$borderColor"
      cursor="pointer"
      hoverStyle={{ bg: '$surfaceHover' }}
      pressStyle={{ bg: '$surfacePress' }}
      focusVisibleStyle={{
        outlineColor: '$outlineColor',
        outlineStyle: 'solid',
        outlineWidth: 2,
        outlineOffset: 2,
      }}
      onPress={onPress}
    >
      <Icon size={18} color={color} />
      <Text flex={1} fontSize="$2" fontWeight="500" numberOfLines={1} ellipsizeMode="middle">
        {text}
      </Text>
      <ChevronRight size={18} color="$textFaint" />
    </XStack>
  );
}
