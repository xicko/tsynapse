import { Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';

type BottomLineProps = {
  readonly title: string;
  readonly detail: string | undefined;
  readonly below?: ReactNode;
  readonly children: ReactNode;
};

export function BottomLine({ title, detail, below, children }: BottomLineProps) {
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
          <Text fontWeight="500" numberOfLines={1}>
            {title}
          </Text>
          <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
            {detail}
          </Text>
        </YStack>
        {children}
      </XStack>
      {below}
    </YStack>
  );
}
