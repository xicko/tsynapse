import { useSheetScrollLimit } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { ScrollView } from 'react-native-actions-sheet';
import { YStack } from 'tamagui';

const focusRing = 4;

export function SheetScroll({ children }: { readonly children: ReactNode }) {
  const maxHeight = useSheetScrollLimit();
  return (
    <ScrollView style={{ maxHeight, margin: -focusRing }} keyboardShouldPersistTaps="handled">
      <YStack gap="$4" p={focusRing} pb="$2">
        {children}
      </YStack>
    </ScrollView>
  );
}
