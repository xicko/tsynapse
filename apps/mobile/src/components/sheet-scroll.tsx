import { scale, useSheetScrollLimit } from '@tsynapse/ui';
import { ScrollView } from '@tsynapse/ui/sheets';
import type { ReactNode } from 'react';
import { YStack } from 'tamagui';

const focusRing = scale.space[1];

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
