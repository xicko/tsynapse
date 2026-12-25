import type { ReactNode } from 'react';
import { Text, View, XStack } from 'tamagui';

import type { Tone } from '../theme/palette';

export type BadgeTone = Tone | 'neutral';

const plain = { text: '$textMuted', surface: '$control', dot: '$borderStrong' } as const;

export function toneOf(tone: BadgeTone) {
  if (tone === 'neutral') return plain;
  return { text: `$${tone}Text`, surface: `$${tone}Surface`, dot: `$${tone}` } as const;
}

type BadgeProps = {
  readonly tone?: BadgeTone;
  readonly children: ReactNode;
};

export function Badge({ tone = 'neutral', children }: BadgeProps) {
  const { text, surface } = toneOf(tone);
  return (
    <XStack
      self="flex-start"
      items="center"
      maxW="100%"
      rounded="$round"
      px="$2"
      py="$0.5"
      bg={surface}
    >
      <Text shrink={1} fontSize="$1" fontWeight="600" color={text} numberOfLines={1}>
        {children}
      </Text>
    </XStack>
  );
}

export function StatusDot({ tone = 'neutral' }: { readonly tone?: BadgeTone }) {
  return <View width={8} height={8} rounded="$round" bg={toneOf(tone).dot} />;
}
