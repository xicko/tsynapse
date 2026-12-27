import { Fold } from '@tsynapse/ui/show/fold';
import type { ReactNode } from 'react';
import { View } from 'tamagui';

type DaysFoldProps = { readonly head: string; readonly children: ReactNode };

export function DaysFold({ head, children }: DaysFoldProps) {
  return (
    <View mx="$-2">
      <Fold head={head}>{children}</Fold>
    </View>
  );
}
