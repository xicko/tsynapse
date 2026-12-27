import { RovingFocusGroup } from '@tamagui/roving-focus';
import { useDirection } from '@tamagui/use-direction';
import type { ComponentProps, ReactNode } from 'react';
import { Platform } from 'react-native';
import { XStack } from 'tamagui';

import { InToolbar } from '../components/in-toolbar';

type FrameProps = Omit<ComponentProps<typeof XStack>, 'role' | 'aria-label' | 'children'>;

type ToolbarProps = FrameProps & { readonly label: string; readonly children: ReactNode };

export function Toolbar({ label, children, ...frame }: ToolbarProps) {
  const dir = useDirection();
  const bar = (
    <XStack role="toolbar" aria-label={label} items="center" gap="$1" {...frame}>
      {children}
    </XStack>
  );
  return (
    <InToolbar value>
      {Platform.OS === 'web' ? (
        <RovingFocusGroup asChild loop orientation="horizontal" dir={dir}>
          {bar}
        </RovingFocusGroup>
      ) : (
        bar
      )}
    </InToolbar>
  );
}
