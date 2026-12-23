import { SmoothHeight } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';

export function BottomBar({ children }: { readonly children: ReactNode }) {
  const insets = useSafeAreaInsets();
  return (
    <YStack bg="$surface" borderTopWidth={1} borderColor="$borderColor">
      <SmoothHeight keeps="bottom">
        <PageColumn kind="text" gap="$2" pt="$3" pb={Math.max(insets.bottom, 12)}>
          {children}
        </PageColumn>
      </SmoothHeight>
    </YStack>
  );
}
