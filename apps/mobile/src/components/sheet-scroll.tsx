import { useSheetScrollLimit } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { ScrollView } from 'react-native-actions-sheet';
import { YStack } from 'tamagui';

const focusRing = 4;

type SheetScrollProps = { readonly shareOfScreen?: number; readonly children: ReactNode };

export function SheetScroll({ shareOfScreen, children }: SheetScrollProps) {
  const maxHeight = useSheetScrollLimit(shareOfScreen);
  return (
    <ScrollView style={{ maxHeight, margin: -focusRing }} keyboardShouldPersistTaps="handled">
      <YStack gap="$4" p={focusRing} pb="$2">
        {children}
      </YStack>
    </ScrollView>
  );
}
