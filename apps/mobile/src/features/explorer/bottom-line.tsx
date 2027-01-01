import { scale, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';

const roomForText = scale.size[12];

type BottomLineProps = {
  readonly title: string;
  readonly detail: string | undefined;
  readonly lines?: number;
  readonly below?: ReactNode;
  readonly children: ReactNode;
};

export function BottomLine({ title, detail, lines = 1, below, children }: BottomLineProps) {
  return (
    <YStack
      bg="$surface"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
      px={pageEdge}
      py="$2"
      gap="$1.5"
    >
      <XStack items="center" flexWrap="wrap" gap="$2" minH="$true">
        <YStack grow={1} shrink={0} flexBasis={roomForText} minW={0} maxW="100%">
          <Text fontWeight="500" numberOfLines={lines}>
            {title}
          </Text>
          <Text fontSize="$2" color="$textMuted" numberOfLines={lines}>
            {detail}
          </Text>
        </YStack>
        <XStack items="center" gap="$2" maxW="100%" marginInlineStart="auto">
          {children}
        </XStack>
      </XStack>
      {below}
    </YStack>
  );
}
