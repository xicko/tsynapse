import { DirectionProvider } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View } from 'react-native';
import { YStack } from 'tamagui';

export const directions = ['ltr', 'rtl'] as const;
export type Direction = (typeof directions)[number];

type InDirectionProps = { readonly direction: Direction; readonly children: ReactNode };

export function InDirection({ direction, children }: InDirectionProps) {
  return (
    <DirectionProvider dir={direction}>
      <View style={{ direction }}>
        <YStack gap="$8">{children}</YStack>
      </View>
    </DirectionProvider>
  );
}
