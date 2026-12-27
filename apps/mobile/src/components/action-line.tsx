import { scale, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

const roomForText = scale.size[12];

type ActionLineProps = {
  readonly title: string;
  readonly detail: string;
  readonly children: ReactNode;
};

export function ActionLine({ title, detail, children }: ActionLineProps) {
  return (
    <XStack items="center" flexWrap="wrap" columnGap="$3" rowGap="$2">
      <YStack role="status" grow={1} shrink={1} flexBasis={roomForText} minW={0}>
        <Text fontSize="$2" fontWeight="600" numberOfLines={2}>
          {title}
        </Text>
        <Text fontSize="$2" color="$textMuted" numberOfLines={2}>
          {detail}
        </Text>
      </YStack>
      <XStack flexWrap="wrap" gap="$2" maxW="100%">
        {children}
      </XStack>
    </XStack>
  );
}
