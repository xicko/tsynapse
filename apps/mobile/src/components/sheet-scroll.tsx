import type { ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { ScrollView } from 'react-native-actions-sheet';
import { YStack } from 'tamagui';

const share = 0.6;
const focusRing = 4;

export function SheetScroll({ children }: { readonly children: ReactNode }) {
  const { height } = useWindowDimensions();
  return (
    <ScrollView
      style={{ maxHeight: height * share, margin: -focusRing }}
      keyboardShouldPersistTaps="handled"
    >
      <YStack gap="$4" p={focusRing} pb="$2">
        {children}
      </YStack>
    </ScrollView>
  );
}
