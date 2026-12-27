import type { ReactNode } from 'react';
import { XStack } from 'tamagui';

import { SheetFooter } from '../sheets/sheet-footer';
import { Button, type ButtonProps } from './button';
import { useShowsDialogs } from './dialog-window';

const equalShare = { grow: 1, shrink: 1, flexBasis: 0 } as const;
const natural = { minW: scale.size[11] } as const;
const growsWithItsWords = { height: 'auto', minH: '$true', py: '$1' } as const;

export function SheetButtons({ children }: { readonly children: ReactNode }) {
  return (
    <SheetFooter>
      <XStack gap="$3" justify="flex-end">
        {children}
      </XStack>
    </SheetFooter>
  );
}

export function SheetButton(props: ButtonProps) {
  return (
    <Button
      {...(useShowsDialogs() ? natural : equalShare)}
      {...growsWithItsWords}
      textProps={upToTwoLines}
      {...props}
    />
  );
}
