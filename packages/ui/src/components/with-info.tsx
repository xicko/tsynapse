import { Info } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { IconButton } from './icon-button';

export type OnInfo = (label: string) => void;

type WithInfoProps = {
  readonly label: string;
  readonly onInfo?: OnInfo | undefined;
  readonly children: ReactNode;
};

export function WithInfo({ label, onInfo, children }: WithInfoProps) {
  if (!onInfo) return children;
  return (
    <XStack items="center" pointerEvents="box-none">
      <View shrink={1} pointerEvents="none">
        {children}
      </View>
      <IconButton
        label={`About ${label}`}
        icon={Info}
        iconColor="$textMuted"
        aria-haspopup="dialog"
        my="$-3"
        ml="$-1"
        onPress={() => onInfo(label)}
      />
    </XStack>
  );
}
