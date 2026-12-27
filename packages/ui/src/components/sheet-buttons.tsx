import type { ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { XStack } from 'tamagui';

import { SheetFooter } from '../sheets/sheet-footer';
import { Button, type ButtonProps } from './button';
import { useShowsDialogs } from './dialog-window';

const equalShare = { grow: 1, shrink: 1, flexBasis: 0 } as const;
const ownWidth = { ...equalShare, flexBasis: 'auto' } as const;
const natural = { minW: 96 } as const;
const largeText = 1.3;

export function SheetButtons({ children }: { readonly children: ReactNode }) {
  return (
    <SheetFooter>
      <XStack gap="$3" justify="flex-end" flexWrap="wrap">
        {children}
      </XStack>
    </SheetFooter>
  );
}

export function SheetButton(props: ButtonProps) {
  const { fontScale } = useWindowDimensions();
  const share = fontScale > largeText ? ownWidth : equalShare;
  return <Button {...(useShowsDialogs() ? natural : share)} {...props} />;
}
