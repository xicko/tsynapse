import type { ReactNode } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { YStack } from 'tamagui';

export const readingWidth = 760;

export function BottomBar({ children }: { readonly children: ReactNode }) {
  const insets = useSafeAreaInsets();
  return (
    <YStack
      px="$4"
      pt="$3"
      pb={Math.max(insets.bottom, 12)}
      bg="$surface"
      borderTopWidth={1}
      borderColor="$borderColor"
    >
      <YStack gap="$2" width="100%" maxW={readingWidth} self="center">
        {children}
      </YStack>
    </YStack>
  );
}
