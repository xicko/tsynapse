import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { insideRow } from './row-shape';
import { RoomOfPicture } from './row-picture';

export function BelowRow({ children }: { readonly children: ReactNode }) {
  return (
    <XStack px={insideRow.px} pb="$3" gap={insideRow.gap}>
      <RoomOfPicture />
      <YStack flex={1} minW={0} gap="$2">
        {children}
      </YStack>
    </XStack>
  );
}
