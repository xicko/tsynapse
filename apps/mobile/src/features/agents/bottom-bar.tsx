import { SmoothHeight } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';

const edge = 12;

const useRoomForSystemBar = () => Math.max(useSafeAreaInsets().bottom - edge, 0);

type PartsProps = { readonly children: ReactNode };

export function PageWithBar({ children }: PartsProps) {
  return <KeyboardFrame mayHide={useRoomForSystemBar()}>{children}</KeyboardFrame>;
}

export function BottomBar({ children }: PartsProps) {
  const room = useRoomForSystemBar();
  return (
    <YStack bg="$surface" borderTopWidth={1} borderColor="$borderColor">
      <SmoothHeight keeps="bottom">
        <PageColumn kind="text" gap="$2" pt="$3" pb={edge + room}>
          {children}
        </PageColumn>
      </SmoothHeight>
    </YStack>
  );
}
