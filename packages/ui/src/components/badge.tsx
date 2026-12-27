import type { ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import type { Tone } from '../theme/palette';
import { Text } from './text';

export type BadgeTone = Tone | 'neutral';

const plain = { text: '$textMuted', surface: '$control', dot: '$borderStrong' } as const;

function toneOf(tone: BadgeTone) {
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
      rounded="$4"
      px="$2"
      py="$0.5"
      bg={surface}
    >
      <Text shrink={1} fontSize="$1" fontWeight="600" color={text} numberOfLines={2}>
        {children}
      </Text>
    </XStack>
  );
}

type StatusDotProps = { readonly tone?: BadgeTone; readonly label?: string };

export function StatusDot({ tone = 'neutral', label }: StatusDotProps) {
  return (
    <View
      width="$2"
      height="$2"
      shrink={0}
      rounded="$round"
      bg={toneOf(tone).dot}
      {...(label ? { role: 'img', 'aria-label': label } : { 'aria-hidden': true })}
    />
  );
}
