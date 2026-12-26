import { Info } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { IconButton } from './icon-button';
import { focusRing } from './pressable';

const whilePressed = 0.6;
const ringInsideTheField = -8;
const onlyTheIcon = {
  hoverStyle: { bg: 'transparent' },
  pressStyle: { bg: 'transparent', opacity: whilePressed },
  focusVisibleStyle: { ...focusRing, bg: 'transparent', outlineOffset: ringInsideTheField },
} as const;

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
        mx="$-1"
        {...onlyTheIcon}
        onPress={() => onInfo(label)}
      />
    </XStack>
  );
}
