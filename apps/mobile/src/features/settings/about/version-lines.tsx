import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { QuietCat } from '@/features/devices/characters/quiet-cat';

export function VersionLines({ children }: { readonly children: ReactNode }) {
  return (
    <XStack items="flex-end" gap="$3" px="$1">
      <YStack flex={1} minW={0} gap="$1">
        {children}
      </YStack>
      <QuietCat scene="looksAround" />
    </XStack>
  );
}
