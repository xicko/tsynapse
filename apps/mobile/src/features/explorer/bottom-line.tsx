import { Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';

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
      <XStack items="center" gap="$2" minH="$true">
        <YStack flex={1} minW={0}>
          <Text fontWeight="500" numberOfLines={lines}>
            {title}
          </Text>
          <Text fontSize="$2" color="$textMuted" numberOfLines={lines}>
            {detail}
          </Text>
        </YStack>
        {children}
      </XStack>
      {below}
    </YStack>
  );
}
