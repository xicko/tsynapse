import type { ReactNode } from 'react';
import { XStack } from 'tamagui';

import { Button, upToTwoLines, type ButtonProps } from './button';
import { useShowsDialogs } from './dialog-window';

const equalShare = { grow: 1, shrink: 1, flexBasis: 0 } as const;
const natural = { minW: 96 } as const;
const growsWithItsWords = { height: 'auto', minH: '$true', py: '$1' } as const;

export function SheetButtons({ children }: { readonly children: ReactNode }) {
  return (
    <XStack gap="$3" justify="flex-end">
      {children}
    </XStack>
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
