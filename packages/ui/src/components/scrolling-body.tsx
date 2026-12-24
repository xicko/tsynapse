import type { ComponentProps } from 'react';
import { YStack } from 'tamagui';

import { SmoothHeight } from './reveal';

const downwards = { overflowX: 'hidden', overflowY: 'auto' } as object;

export function ScrollingBody({ children, ...props }: ComponentProps<typeof YStack>) {
  return (
    <YStack shrink={1} minH={0} style={downwards} {...props}>
      <YStack shrink={0} overflow="hidden">
        <SmoothHeight>{children}</SmoothHeight>
      </YStack>
    </YStack>
  );
}
